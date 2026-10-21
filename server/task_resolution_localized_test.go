package server

import (
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestTaskLLMResolutionLocalized(t *testing.T) {
	for _, c := range []struct{ label, msg string }{
		{"reasonLLMProfileMissing", reasonLLMProfileMissing},
		{"reasonLLMProfileNoAPIKey", reasonLLMProfileNoAPIKey},
		{"reasonLLMProfileInvalid", reasonLLMProfileInvalid},
		{"reasonTaskLLMChainExhausted", reasonTaskLLMChainExhausted},
		{"reasonNoLLMAvailable", reasonNoLLMAvailable},
		{"sourceNameGlobalConfig", sourceNameGlobalConfig},
	} {
		assertEnglishMessage(t, c.label, c.msg)
	}

	s := &Server{}

	missing := s.resolutionFromProfile(nil, "task_chain")
	if missing.Available {
		t.Fatalf("nil profile must be unavailable, got %+v", missing)
	}
	if missing.Reason != reasonLLMProfileMissing {
		t.Fatalf("nil profile reason = %q, want %q", missing.Reason, reasonLLMProfileMissing)
	}
	assertEnglishMessage(t, "resolutionFromProfile(nil).Reason", missing.Reason)

	noKey := s.resolutionFromProfile(&db.LLMProfile{Name: "p", Format: "openai", Model: "m"}, "task_chain")
	if noKey.Available {
		t.Fatalf("blank API key must be unavailable, got %+v", noKey)
	}
	if noKey.Reason != reasonLLMProfileNoAPIKey {
		t.Fatalf("blank-key reason = %q, want %q", noKey.Reason, reasonLLMProfileNoAPIKey)
	}
	assertEnglishMessage(t, "resolutionFromProfile(noKey).Reason", noKey.Reason)
}
