package notify

import "testing"

func TestParseFilterMalformedFallsBackToMatchAll(t *testing.T) {

	cases := []struct {
		name string
		raw  string
	}{
		{"empty input", ""},
		{"invalid JSON", `{not json`},
		{"truncated JSON", `{"min_severity":`},
		{"type mismatch", `{"min_severity": 123, "task_ids": "abc"}`},
		{"partially decoded object", `{"min_severity": "critical", "task_ids": "abc", "vulnclass_exclude": ["XSS"]}`},
		{"top-level array", `[1,2,3]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := ParseFilter([]byte(tc.raw))
			if f.MinSeverity != "" || len(f.TaskIDs) != 0 || len(f.AssetIDs) != 0 {
				t.Fatalf("TestParseFilterMalformedFallsBackToMatchAll: unexpected result (%+v)", f)
			}

			ev := Snapshot{Kind: EventFindingCreated, Severity: "low", VulnClass: "XSS"}
			if !Match(f, ev) {
				t.Fatal("TestParseFilterMalformedFallsBackToMatchAll: unexpected result")
			}
		})
	}
}

func TestMatchSeverityThreshold(t *testing.T) {
	ev := func(sev string) Snapshot {
		return Snapshot{Kind: EventFindingCreated, Severity: sev}
	}
	cases := []struct {
		min    string
		sev    string
		expect bool
	}{
		{"", "low", true},
		{"", "critical", true},
		{"high", "critical", true},
		{"high", "high", true},
		{"high", "medium", false},
		{"high", "low", false},
		{"critical", "high", false},
		{"critical", "critical", true},

		{"low", "", false},
		{"low", "unknown", false},
		{"", "", true},
	}
	for _, tc := range cases {
		got := Match(Filter{MinSeverity: tc.min}, ev(tc.sev))
		if got != tc.expect {
			t.Errorf("TestMatchSeverityThreshold: unexpected result (%q, %q, %v, %v)", tc.min, tc.sev, tc.expect, got)
		}
	}
}

func TestMatchScopeRestrictions(t *testing.T) {
	ev := Snapshot{
		Kind:      EventFindingCreated,
		Severity:  "high",
		TaskID:    7,
		AssetIDs:  []int64{10, 20},
		VulnClass: "SQLinjection",
	}
	cases := []struct {
		name   string
		filter Filter
		expect bool
	}{
		{"empty scope is unlimited", Filter{}, true},
		{"task matches", Filter{TaskIDs: []int64{7}}, true},
		{"task does not match", Filter{TaskIDs: []int64{8}}, false},
		{"one of multiple tasks matches", Filter{TaskIDs: []int64{8, 7}}, true},
		{"overlapping assets", Filter{AssetIDs: []int64{20, 99}}, true},
		{"disjoint assets", Filter{AssetIDs: []int64{99}}, false},
		{"task and asset match", Filter{TaskIDs: []int64{7}, AssetIDs: []int64{10}}, true},
		{"task matches but asset does not", Filter{TaskIDs: []int64{7}, AssetIDs: []int64{99}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Match(tc.filter, ev); got != tc.expect {
				t.Errorf("TestMatchScopeRestrictions: unexpected result (%v, %v)", tc.expect, got)
			}
		})
	}
}

func TestMatchVulnClassKeywords(t *testing.T) {
	ev := func(class string) Snapshot {
		return Snapshot{Kind: EventFindingCreated, Severity: "high", VulnClass: class}
	}
	cases := []struct {
		name   string
		filter Filter
		class  string
		expect bool
	}{
		{"include empty accepts all", Filter{}, "arbitrary class", true},
		{"include match", Filter{VulnClassInclude: []string{"SQL"}}, "SQLinjection", true},
		{"include no match", Filter{VulnClassInclude: []string{"command execution"}}, "SQLinjection", false},
		{"include any keyword matches", Filter{VulnClassInclude: []string{"command execution", "SQL"}}, "SQLinjection", true},
		{"case insensitive", Filter{VulnClassInclude: []string{"sql"}}, "SQLinjection", true},
		{"exclude match excludes", Filter{VulnClassExclude: []string{"information disclosure"}}, "information disclosure", false},
		{"exclude no match accepts", Filter{VulnClassExclude: []string{"information disclosure"}}, "SQLinjection", true},

		{"exclusion takes precedence", Filter{
			VulnClassInclude: []string{"SQL"},
			VulnClassExclude: []string{"injection"},
		}, "SQLinjection", false},

		{"blank keywords ignored", Filter{VulnClassInclude: []string{"", "  "}}, "SQLinjection", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Match(tc.filter, ev(tc.class)); got != tc.expect {
				t.Errorf("TestMatchVulnClassKeywords: unexpected result (%v, %v)", tc.expect, got)
			}
		})
	}
}

func TestMatchStatusChangeRequiresOptIn(t *testing.T) {
	ev := Snapshot{Kind: EventFindingStatusChanged, Severity: "critical", FromStatus: "pending", ToStatus: "fixed"}

	if Match(Filter{MinSeverity: "low"}, ev) {
		t.Fatal("TestMatchStatusChangeRequiresOptIn: unexpected result")
	}
	if !Match(Filter{OnStatusChange: true}, ev) {
		t.Fatal("TestMatchStatusChangeRequiresOptIn: unexpected result")
	}

	created := Snapshot{Kind: EventFindingCreated, Severity: "critical"}
	if !Match(Filter{MinSeverity: "low"}, created) {
		t.Fatal("TestMatchStatusChangeRequiresOptIn: unexpected result")
	}
}
