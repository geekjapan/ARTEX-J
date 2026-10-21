package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/db"
)

func decodeErrorField(t *testing.T, body []byte) string {
	t.Helper()
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("response JSON parse failed: %v (body %s)", err, body)
	}
	return resp.Error
}

func TestTaskCategoryErrorConstantsLocalized(t *testing.T) {
	cases := map[string]string{
		"errTaskCatRequestTooLarge": errTaskCatRequestTooLarge,
		"errTaskCatNameEmpty":       errTaskCatNameEmpty,
		"errTaskCatNameTooLong":     errTaskCatNameTooLong,
		"errTaskCatNameConflict":    errTaskCatNameConflict,
		"errTaskCatInvalidID":       errTaskCatInvalidID,
		"errTaskCatBatchSizeFmt":    fmt.Sprintf(errTaskCatBatchSizeFmt, db.MaxTaskCategoryBatchSize),
	}
	for label, msg := range cases {
		assertEnglishMessage(t, label, msg)
	}
}

func TestTaskCategoryResponsesLocalized(t *testing.T) {
	decodeCase := func(name, body string) string {
		req := httptest.NewRequest(http.MethodPost, "/api/task-categories", strings.NewReader(body))
		rec := httptest.NewRecorder()
		if _, ok := decodeTaskCategoryRequest(rec, req); ok {
			t.Fatalf("%s: validation must fail (status=%d)", name, rec.Code)
		}
		return decodeErrorField(t, rec.Body.Bytes())
	}
	assertEnglishMessage(t, "name-empty", decodeCase("name-empty", `{"name":"   "}`))
	assertEnglishMessage(t, "name-too-long",
		decodeCase("name-too-long", `{"name":"`+strings.Repeat("あ", db.MaxTaskCategoryNameRunes+1)+`"}`))
	assertEnglishMessage(t, "too-large",
		decodeCase("too-large", `{"name":"`+strings.Repeat("a", maxTaskCategoryRequestBytes+1)+`"}`))

	rec := httptest.NewRecorder()
	if _, ok := parseCategoryIDField(rec, json.RawMessage("0")); ok {
		t.Fatal("invalid id must be rejected")
	}
	assertEnglishMessage(t, "invalid-id", decodeErrorField(t, rec.Body.Bytes()))

	rec = httptest.NewRecorder()
	writeTaskCategoryError(rec, db.ErrTaskCategoryNameConflict)
	if rec.Code != http.StatusConflict {
		t.Fatalf("conflict status=%d, want 409", rec.Code)
	}
	assertEnglishMessage(t, "name-conflict", decodeErrorField(t, rec.Body.Bytes()))

	req := httptest.NewRequest(http.MethodPost, "/api/tasks/category/batch",
		strings.NewReader(`{"task_ids":[],"category_id":null}`))
	rec = httptest.NewRecorder()
	(&Server{}).updateTasksCategoryBatch(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty batch status=%d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	assertEnglishMessage(t, "batch-size", decodeErrorField(t, rec.Body.Bytes()))
}
