package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAssetErrorConstantsLocalized(t *testing.T) {
	cases := map[string]string{
		"errTaskAssetRequestTooLarge": errTaskAssetRequestTooLarge,
		"errTaskAssetScopeConflict":   errTaskAssetScopeConflict,
		"errCompanyRequestTooLarge":   errCompanyRequestTooLarge,
		"errCompanyNameConflict":      errCompanyNameConflict,
	}
	for label, msg := range cases {
		assertEnglishMessage(t, label, msg)
	}
}

func TestTaskAssetProvenanceLocalized(t *testing.T) {
	cases := map[string]string{
		"taskAssetSourceAPISummary":  taskAssetSourceAPISummary,
		"taskAssetSourceTaskSummary": taskAssetSourceTaskSummary,
	}
	for label, msg := range cases {
		assertEnglishMessage(t, label, msg)
	}
}

func TestAssetResponsesLocalized(t *testing.T) {
	s := &Server{m: &Manager{tasks: map[string]*Task{"1": {ID: "1"}}}}

	conflictReq := httptest.NewRequest(http.MethodPost, "/api/tasks/1/assets",
		strings.NewReader(`{"scope":["example.com"],"asset_ids":[1]}`))
	conflictReq.SetPathValue("id", "1")
	rec := httptest.NewRecorder()
	s.attachTaskAssets(rec, conflictReq)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("scope+asset_ids status=%d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	assertEnglishMessage(t, "scope-conflict", decodeErrorField(t, rec.Body.Bytes()))

	bigReq := httptest.NewRequest(http.MethodPost, "/api/tasks/1/assets",
		strings.NewReader(`{"source_summary":"`+strings.Repeat("a", maxTaskAssetRequestBytes+1)+`"}`))
	bigReq.SetPathValue("id", "1")
	rec = httptest.NewRecorder()
	s.attachTaskAssets(rec, bigReq)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("task asset too-large status=%d, want 413 (body %s)", rec.Code, rec.Body.String())
	}
	assertEnglishMessage(t, "task-asset-too-large", decodeErrorField(t, rec.Body.Bytes()))

	compReq := httptest.NewRequest(http.MethodPost, "/api/companies",
		strings.NewReader(`{"name":"`+strings.Repeat("a", maxCompanyMutationBodyBytes+1)+`"}`))
	rec = httptest.NewRecorder()
	var dst map[string]any
	if ok := decodeCompanyMutationRequest(rec, compReq, &dst); ok {
		t.Fatalf("company too-large body should not decode (status=%d)", rec.Code)
	}
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("company too-large status=%d, want 413 (body %s)", rec.Code, rec.Body.String())
	}
	assertEnglishMessage(t, "company-too-large", decodeErrorField(t, rec.Body.Bytes()))
}
