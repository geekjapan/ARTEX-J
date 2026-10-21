package notify

import (
	"errors"
	"strings"
	"testing"
)

func TestFilterValidateLocalized(t *testing.T) {
	err := Filter{MinSeverity: "hgih"}.Validate()
	if err == nil {
		t.Fatal("TestFilterValidateLocalized: unexpected result")
	}
	assertEnglish(t, "Filter.Validate", err.Error())

	for _, tok := range []string{"low", "medium", "high", "critical"} {
		if !strings.Contains(err.Error(), tok) {
			t.Errorf("TestFilterValidateLocalized: unexpected result (%q, %q)", tok, err.Error())
		}
	}

	if err := (Filter{MinSeverity: "high"}).Validate(); err != nil {
		t.Errorf("TestFilterValidateLocalized: unexpected result (%v)", err)
	}
	if err := (Filter{}).Validate(); err != nil {
		t.Errorf("TestFilterValidateLocalized: unexpected result (%v)", err)
	}
}

func TestPrepareConfigUpdateUnknownKindLocalized(t *testing.T) {
	_, err := PrepareConfigUpdate("definitely-not-a-channel", map[string]any{}, map[string]any{})
	if err == nil {
		t.Fatal("TestPrepareConfigUpdateUnknownKindLocalized: unexpected result")
	}
	assertEnglish(t, "PrepareConfigUpdate unknown kind", err.Error())
}

func TestDestinationChangedErrorLocalized(t *testing.T) {
	_, err := PrepareConfigUpdate("webhook",
		map[string]any{
			"url":     "https://old.example.com/hook",
			"headers": map[string]any{"Authorization": "Bearer real-token"},
		},
		map[string]any{"url": "https://attacker.example.com/hook"},
	)
	if err == nil {
		t.Fatal("TestDestinationChangedErrorLocalized: unexpected result")
	}
	var de *ErrDestinationChangedWithoutCredentials
	if !errors.As(err, &de) {
		t.Fatalf("TestDestinationChangedErrorLocalized: unexpected result (%T)", err)
	}
	assertEnglish(t, "ErrDestinationChangedWithoutCredentials", err.Error())

	if !strings.Contains(err.Error(), "url") || !strings.Contains(err.Error(), "headers") {
		t.Errorf("TestDestinationChangedErrorLocalized: unexpected result (%q)", err.Error())
	}
}

func TestRejectMaskedInContainersLocalized(t *testing.T) {
	_, err := PrepareConfigUpdate("webhook",
		map[string]any{},
		map[string]any{"headers": map[string]any{"Authorization": MaskedPrefix + ":…abc123"}},
	)
	if err == nil {
		t.Fatal("TestRejectMaskedInContainersLocalized: unexpected result")
	}
	assertEnglish(t, "rejectMaskedInContainers", err.Error())

	if !strings.Contains(err.Error(), MaskedPrefix) {
		t.Errorf("TestRejectMaskedInContainersLocalized: unexpected result (%q)", err.Error())
	}
}
