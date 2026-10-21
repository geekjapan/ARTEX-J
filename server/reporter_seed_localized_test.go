package server

import "testing"

func TestReporterSeedLabelsLocalized(t *testing.T) {
	assertEnglishMessage(t, "reporter_name", reporterAgentName)
	assertEnglishMessage(t, "reporter_description", reporterAgentDescription)
}
