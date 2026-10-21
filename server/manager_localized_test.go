package server

import "testing"

func TestSetWorkersErrorLocalized(t *testing.T) {
	err := (&Manager{}).SetWorkers(0)
	if err == nil {
		t.Fatal("zero work agents must be rejected")
	}
	assertEnglishMessage(t, "set_workers_nonpositive", err.Error())
}
