package notify

import (
	"encoding/json"
	"fmt"
	"strings"
)

// MaskedPrefix identifies an unchanged credential in update requests. A suffix hint distinguishes saved credentials without revealing the full value.
const MaskedPrefix = "__masked__"

// MaskedValue hides short credentials entirely and reveals only the last six characters of longer values for identification.
func MaskedValue(secret string) string {
	if len(secret) <= 6 {
		return MaskedPrefix
	}
	return MaskedPrefix + ":…" + secret[len(secret)-6:]
}

// IsMasked detects an unchanged masked value.
func IsMasked(v string) bool { return strings.HasPrefix(v, MaskedPrefix) }

// MaskConfig copies configuration and masks credentials. Unknown channel kinds return an empty map rather than risking disclosure of unclassified fields.
func MaskConfig(kind string, cfg map[string]any) map[string]any {
	channel, ok := Get(kind)
	if !ok {
		return map[string]any{}
	}
	secrets := map[string]bool{}
	for _, k := range channel.SecretKeys() {
		secrets[k] = true
	}
	out := make(map[string]any, len(cfg))
	for k, v := range cfg {
		if !secrets[k] {
			out[k] = v
			continue
		}

		if s, ok := v.(string); ok {
			out[k] = MaskedValue(s)
			continue
		}
		out[k] = MaskedPrefix
	}
	return out
}

// ErrDestinationChangedWithoutCredentials requires explicit credential choices when changing the destination.
type ErrDestinationChangedWithoutCredentials struct {
	Changed []string // Changed destination keys
	Missing []string // Credential keys requiring an explicit choice
}

func (e *ErrDestinationChangedWithoutCredentials) Error() string {
	return "Destination fields (" + strings.Join(e.Changed, ", ") + ") changed. Re-enter credential fields (" +
		strings.Join(e.Missing, ", ") + "): provide new values, or leave them empty if credentials are no longer needed. " +
		"Existing credentials belong to the previous destination and must not be forwarded to a new one."
}

// PrepareConfigUpdate prevents old credentials from being sent to a new destination. Any destination change requires every credential field to contain a new value or an explicit empty string. Missing or masked values are rejected. Automatically discarding credentials would silently disable optional authentication.
func PrepareConfigUpdate(kind string, stored, incoming map[string]any) (map[string]any, error) {
	channel, ok := Get(kind)
	if !ok {
		return nil, fmt.Errorf("Unregistered channel type: %q", kind)
	}
	secrets := channel.SecretKeys()
	destinations := channel.DestinationKeys()

	if err := rejectMaskedInContainers(incoming, secrets); err != nil {
		return nil, err
	}

	var changed []string
	for _, key := range destinations {
		raw, present := incoming[key]
		if !present {
			continue
		}
		s, isStr := raw.(string)
		if isStr && IsMasked(s) {
			continue
		}
		if !sameConfigValue(raw, stored[key]) {
			changed = append(changed, key)
		}
	}
	if len(changed) == 0 {

		return MergeConfig(stored, incoming), nil
	}

	var missing []string
	for _, key := range secrets {
		raw, present := incoming[key]
		if !present {
			missing = append(missing, key)
			continue
		}
		if s, isStr := raw.(string); isStr && IsMasked(s) {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return nil, &ErrDestinationChangedWithoutCredentials{Changed: changed, Missing: missing}
	}
	return MergeConfig(stored, incoming), nil
}

func rejectMaskedInContainers(incoming map[string]any, secretKeys []string) error {
	for _, key := range secretKeys {
		raw, present := incoming[key]
		if !present {
			continue
		}
		if _, isStr := raw.(string); isStr {
			continue
		}
		encoded, err := json.Marshal(raw)
		if err != nil {
			continue
		}
		if strings.Contains(string(encoded), MaskedPrefix) {
			return fmt.Errorf("Field %s contains a masking marker (%q). Leave the entire field unchanged to keep its current value, or submit a complete new value; masking markers cannot appear inside structured values",
				key, MaskedPrefix)
		}
	}
	return nil
}

func sameConfigValue(a, b any) bool {
	if isBlankConfigValue(a) && isBlankConfigValue(b) {
		return true
	}
	ra, errA := json.Marshal(a)
	rb, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return false
	}
	return string(ra) == string(rb)
}

func isBlankConfigValue(v any) bool {
	if v == nil {
		return true
	}
	s, ok := v.(string)
	return ok && strings.TrimSpace(s) == ""
}

// MergeConfig preserves masked and omitted values, removes explicitly blank strings, and replaces other supplied values. Empty strings intentionally express clearing a field.
func MergeConfig(stored, incoming map[string]any) map[string]any {
	out := make(map[string]any, len(stored)+len(incoming))
	for k, v := range stored {
		out[k] = v
	}
	for k, v := range incoming {
		if s, ok := v.(string); ok {
			if IsMasked(s) {
				continue
			}
			if strings.TrimSpace(s) == "" {
				delete(out, k)
				continue
			}
			out[k] = s
			continue
		}
		out[k] = v
	}
	return out
}
