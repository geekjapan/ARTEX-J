// Package notify implements the IM / email push channel adapters for vulnerability
// findings.
//
// Layering: this package is a **leaf package** that depends only on the standard
// library. It knows neither the database nor server. Channel configuration is
// passed in as map[string]any (corresponding to the notification_channels.config
// JSONB column), and the content to push is passed in as a Message. The benefit of
// this split is that the truly error-prone parts — signature computation, UTF-8
// truncation, filter matching — can be unit-tested without PostgreSQL, while the
// host only does orchestration on the server side.
//
// Concurrency contract: Channel implementations must be **stateless**. The same
// Channel instance is shared concurrently by multiple channel configurations (even
// multiple bot instances of the same channel); all credentials are passed in via
// the cfg parameter, and caching things like a webhook URL into fields of the
// implementation itself is not allowed.
package notify

import (
	"fmt"
	"strings"
)

// Channel kind identifiers. The values are also the valid set of
// notification_channels.kind, whitelisted on the server side (same approach as
// findings.status — no DB CHECK constraint, so adding channels later is easy).
const (
	KindDingTalk = "dingtalk" // DingTalk custom bot
	KindFeishu   = "feishu"   // Feishu (incl. Lark) custom bot
	KindWeCom    = "wecom"    // WeCom group bot
	KindWebhook  = "webhook"  // Generic webhook: custom method/headers/JSON template
	KindTelegram = "telegram" // Telegram Bot API
	KindEmail    = "email"    // SMTP email
	KindSlack    = "slack"    // Slack Incoming Webhook
	KindTeams    = "teams"    // Microsoft Teams Workflows webhook
)

// Event kinds, corresponding to notification_events.kind.
const (
	EventFindingCreated       = "finding_created"
	EventFindingStatusChanged = "finding_status_changed"
)

// InitKind is the fallback value for an empty kind in config.
const InitKind = KindDingTalk

// severityRank maps vulnerability severity to comparable ordinals. Unknown
// severities return 0, so any min_severity setting keeps unknown severities
// out — when in doubt, do not push, to avoid false-positive floods.
var severityRank = map[string]int{
	"low":      1,
	"medium":   2,
	"high":     3,
	"critical": 4,
}

// SeverityRank returns the ordinal of a severity; unknown severities return 0.
func SeverityRank(severity string) int { return severityRank[severity] }

// Lang supplies the active display language. Unknown or unset languages fall
// back to English.
var Lang func() string

func labelLang() string {
	if Lang != nil {
		switch v := Lang(); v {
		case "en", "ja":
			return v
		}
	}
	return "en"
}

var severityLabels = map[string]map[string]string{
	"en": {"critical": "🔴 Critical", "high": "🟠 High", "medium": "🟡 Medium", "low": "🔵 Low", "info": "⚪ Info"},
	"ja": {"critical": "🔴 重大", "high": "🟠 高", "medium": "🟡 中", "low": "🔵 低", "info": "⚪ 情報"},
}

var statusLabels = map[string]map[string]string{
	"en": {"pending": "Pending", "in_progress": "In progress", "confirmed": "Confirmed", "resolved": "Resolved", "fixed": "Fixed", "false_positive": "False positive", "ignored": "Ignored", "duplicate": "Duplicate", "risk_accepted": "Risk accepted"},
	"ja": {"pending": "対応待ち", "in_progress": "対応中", "confirmed": "確認済み", "resolved": "対応済み", "fixed": "修正済み", "false_positive": "誤検知", "ignored": "無視", "duplicate": "重複", "risk_accepted": "リスク受容"},
}

// SeverityLabel returns the severity name with an emoji, used in message titles
// and card coloring. Unknown severities are echoed as-is, never invented; an
// empty severity has no label at all (""), and callers drop the label and its
// separator rather than render "[] name" — see withSeverity.
func SeverityLabel(severity string) string {
	severity = strings.TrimSpace(severity)
	if v, ok := severityLabels[labelLang()][severity]; ok {
		return v
	}
	return severity
}

// severityOrder is the order severity counts are listed in digest headers.
var severityOrder = []string{"critical", "high", "medium", "low", "info"}

// withSeverity puts the severity label in front of text using format, whose two
// verbs are the label and the text (for example "[%s] %s" or "%s · %s"). With
// no label (empty severity) it returns text alone, so a finding without a
// severity reads "name", not "[] name" or " · name".
func withSeverity(format, severity, text string) string {
	return withSeverityEscaped(format, severity, text, func(s string) string { return s })
}

// withSeverityEscaped is withSeverity with the label passed through esc first.
// The severity comes from the model as free text and an unknown one is echoed
// as its label, so a channel that renders markup must escape the label like any
// other finding text (Markdown channels pass markdownText).
func withSeverityEscaped(format, severity, text string, esc func(string) string) string {
	label := SeverityLabel(severity)
	if label == "" {
		return text
	}
	return fmt.Sprintf(format, esc(label), text)
}

// StatusLabel maps a handling status to a human-readable label, used in
// status-change messages.
func StatusLabel(status string) string {
	if v, ok := statusLabels[labelLang()][status]; ok {
		return v
	}
	return status
}

// AtLeast reports whether severity reaches the min threshold. An empty min means
// no threshold, everything passes. Note that unknown severities have ordinal 0
// and are rejected by any non-empty min (see the severityRank comment).
func AtLeast(severity, min string) bool {
	if min == "" {
		return true
	}
	return SeverityRank(severity) >= SeverityRank(min)
}
