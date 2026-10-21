package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func TestTaskTemplateErrorConstantsLocalized(t *testing.T) {
	assertEnglishMessage(t, "request-too-large", errTaskTemplateRequestTooLarge)
	assertEnglishMessage(t, "name-conflict", errTaskTemplateNameConflict)
	assertEnglishMessage(t, "rule-invalid", errTaskTemplateRuleInvalid)
	assertEnglishMessage(t, "no-fields", errTaskTemplateNoFields)
	assertEnglishMessage(t, "field-too-long",
		fmt.Sprintf(errTaskTemplateFieldTooLongFmt, "name", db.MaxTaskTemplateNameRunes))
}

func TestTaskTemplateResponsesLocalized(t *testing.T) {
	body := `{"name":"` + strings.Repeat("a", maxTaskTemplateRequestBytes+1) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/task-templates", strings.NewReader(body))
	rec := httptest.NewRecorder()
	var decoded taskTemplateRequest
	if _, ok := decodeTaskTemplateRequest(rec, req, &decoded); ok {
		t.Fatalf("too-large: decoding must fail (status=%d)", rec.Code)
	}
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("too-large status=%d, want 413", rec.Code)
	}
	assertEnglishMessage(t, "too-large", decodeErrorField(t, rec.Body.Bytes()))

	longName := strings.Repeat("あ", db.MaxTaskTemplateNameRunes+1)
	err := validateTaskTemplateRequest(taskTemplateRequest{Name: &longName})
	if err == nil {
		t.Fatal("name-too-long: validation must fail")
	}
	assertEnglishMessage(t, "name-too-long", err.Error())

	rec = httptest.NewRecorder()
	writeTaskTemplateErr(rec, db.ErrTaskTemplateNameConflict)
	if rec.Code != http.StatusConflict {
		t.Fatalf("name-conflict status=%d, want 409", rec.Code)
	}
	assertEnglishMessage(t, "name-conflict-response", decodeErrorField(t, rec.Body.Bytes()))
}
