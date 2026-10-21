package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdateMessageConstantsLocalized(t *testing.T) {
	assertEnglishMessage(t, "updateMsgPreparing", updateMsgPreparing)
	assertEnglishMessage(t, "updateMsgFailed", updateMsgFailed)
	assertEnglishMessage(t, "updateMsgStaged", updateMsgStaged)
	assertEnglishMessage(t, "updateErrInProgress", updateErrInProgress)
	assertEnglishMessage(t, "updateErrRollbackInProgress", updateErrRollbackInProgress)

	notRelease := fmt.Sprintf(updateErrNotReleaseFmt, "v0.0.0-dev")
	assertEnglishMessage(t, "updateErrNotReleaseFmt", notRelease)
	if !strings.Contains(notRelease, "v0.0.0-dev") {
		t.Fatalf("updateErrNotReleaseFmt: version placeholder was not substituted: %q", notRelease)
	}
	latest := fmt.Sprintf(updateErrAlreadyLatestFmt, "v1.2.3")
	assertEnglishMessage(t, "updateErrAlreadyLatestFmt", latest)
	if !strings.Contains(latest, "v1.2.3") {
		t.Fatalf("updateErrAlreadyLatestFmt: version placeholder was not substituted: %q", latest)
	}
}

func TestUpdateProgressMessagesLocalized(t *testing.T) {
	h := &updateHub{subs: map[chan updateProgress]struct{}{}}

	if !h.begin("v1.2.3") {
		t.Fatal("first begin call must return true")
	}
	cur, running := h.snapshot()
	if !running {
		t.Fatal("must be running after begin")
	}
	if cur.Message != updateMsgPreparing {
		t.Fatalf("preparation message mismatch: %q", cur.Message)
	}
	if h.begin("v1.2.4") {
		t.Fatal("begin must return false while running")
	}

	h.finish(errors.New("download failed"))
	cur, running = h.snapshot()
	if running {
		t.Fatal("must stop running after finish")
	}
	if cur.Message != updateMsgFailed {
		t.Fatalf("failure message mismatch: %q", cur.Message)
	}

	h.finish(nil)
	cur, _ = h.snapshot()
	if cur.Message != updateMsgStaged {
		t.Fatalf("ready message mismatch: %q", cur.Message)
	}
}

func TestUpdateRollbackInProgressLocalized(t *testing.T) {
	updHub.mu.Lock()
	prev := updHub.running
	updHub.running = true
	updHub.mu.Unlock()
	defer func() {
		updHub.mu.Lock()
		updHub.running = prev
		updHub.mu.Unlock()
	}()

	s := &Server{}
	req := httptest.NewRequest(http.MethodPost, "/api/update/rollback", nil)
	rec := httptest.NewRecorder()
	s.updateRollback(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status code 409 want, got %d (body %s)", rec.Code, rec.Body.Bytes())
	}
	msg := decodeErrorField(t, rec.Body.Bytes())
	assertEnglishMessage(t, "updateRollback in progress 409", msg)
	if msg != updateErrRollbackInProgress {
		t.Fatalf("rollback rejection message mismatch: %q", msg)
	}
}
