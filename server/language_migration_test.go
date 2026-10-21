package server

import (
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/traffic"
	"testing"
)

func TestHistoricalLanguageDefaultsMigrateWithoutChangingCustomText(t *testing.T) {
	s, _, _ := trafficEvidenceServer(t)
	pg := s.m.pg
	const hostFlag = "finding_workflow_tools_v4_english_source"
	const reporterFlag = "reporter_trigger_evidence_version_v2_english"
	for _, flag := range []string{hostFlag, reporterFlag} {
		previous, found, err := pg.GetSetting(flag)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if found {
				_ = pg.SetSetting(flag, previous)
			} else {
				_, _ = pg.Exec(`DELETE FROM settings WHERE key=$1`, flag)
			}
		})
	}
	search, err := pg.GetTool("traffic_search")
	if err != nil || search == nil {
		t.Fatalf("traffic tool: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pg.Exec(`UPDATE tools SET description=$1 WHERE key='traffic_search'`, search.Description)
	})

	for _, old := range []string{"\u67e5\u8be2\u8bb0\u5f55\u4ee3\u7406\u5df2\u6293\u53d6\u7684\u76ee\u6807\u6d41\u91cf\uff08\u5fc5\u987b\u6307\u5b9a host\uff0c\u53ef\u518d\u6309 URL \u5b50\u4e32\u6216\u6b63\u6587\u5173\u952e\u8bcd\u8fc7\u6ee4\uff09\u3002body_contains \u4f1a\u5728\u5df2\u6293\u53d6\u7684\u8bf7\u6c42/\u54cd\u5e94\u5934\u4e0e\u6b63\u6587\u4e2d\u505a\u5168\u6587\u641c\u7d22\uff0c\u652f\u6301\u4efb\u610f\u5b50\u4e32\u548c\u4e2d\u6587\uff08\u81f3\u5c11 3 \u4e2a\u5b57\u7b26\uff09\uff0c\u53ef\u7528\u6765\u627e\u54cd\u5e94\u91cc\u7684\u5bc6\u7801\u3001\u5bc6\u94a5\u3001\u62a5\u9519\u3001\u5185\u7f51\u5730\u5740\u7b49\u3002\u4ec5\u8fd4\u56de\u6781\u8f7b\u91cf\u7d22\u5f15(id/method/url/status/resp_len)\uff0c\u4e0d\u542b\u4efb\u4f55\u54cd\u5e94\u5185\u5bb9\u3002\u9ed8\u8ba4\u53ea\u8fd4\u56de 3 \u6761\u3001\u6bcf\u9875\u6700\u591a 10 \u6761\uff1b\u7ed3\u679c\u591a\u65f6\u7528 page \u7ffb\u9875\uff08page=0 \u8d77\uff09\uff1b\u8981\u770b\u67d0\u6761\u7684\u8bf7\u6c42/\u54cd\u5e94\u539f\u6587\u7528 traffic_get(id)\u3002\u56de\u770b\u5df2\u8bbf\u95ee\u8d44\u6e90\u3001\u627e\u7aef\u70b9\u5148\u7528\u5b83\uff0c\u907f\u514d\u91cd\u590d curl \u540c\u4e00 URL\u3002", "\u67e5\u8be2\u8bb0\u5f55\u4ee3\u7406\u5df2\u6293\u53d6\u7684\u76ee\u6807\u6d41\u91cf\uff08\u5fc5\u987b\u6307\u5b9a host\uff1b\u652f\u6301\u88f8\u4e3b\u673a\u3001\u4e3b\u673a:\u7aef\u53e3\u6216\u5b8c\u6574 URL\uff0c\u53ef\u518d\u6309 URL \u5b50\u4e32\u6216\u6b63\u6587\u5173\u952e\u8bcd\u8fc7\u6ee4\uff09\u3002\u6307\u5b9a\u7aef\u53e3\u65f6\u53ea\u8fd4\u56de\u8be5\u670d\u52a1\u7684\u6d41\u91cf\uff0c\u907f\u514d\u540c\u4e00 IP \u7684\u4e0d\u540c\u7aef\u53e3\u4e32\u5305\u3002body_contains \u4f1a\u5728\u5df2\u6293\u53d6\u7684\u8bf7\u6c42/\u54cd\u5e94\u5934\u4e0e\u6b63\u6587\u4e2d\u505a\u5168\u6587\u641c\u7d22\uff0c\u652f\u6301\u4efb\u610f\u5b50\u4e32\u548c\u4e2d\u6587\uff08\u81f3\u5c11 3 \u4e2a\u5b57\u7b26\uff09\u3002\u4ec5\u8fd4\u56de\u6781\u8f7b\u91cf\u7d22\u5f15(id/method/url/status/resp_len)\uff0c\u4e0d\u542b\u54cd\u5e94\u5185\u5bb9\uff1b\u7ed3\u679c\u975e\u7a7a\u540e\u5fc5\u987b\u7528 traffic_get \u9010\u6761\u6838\u5b9e\u8bf7\u6c42/\u54cd\u5e94\uff0c\u518d\u628a\u786e\u5b9e\u652f\u6301\u5f53\u524d\u6f0f\u6d1e\u7684 ID \u4ea4\u7ed9 bind_finding_traffic\u3002\u9ed8\u8ba4\u53ea\u8fd4\u56de 3 \u6761\u3001\u6bcf\u9875\u6700\u591a 10 \u6761\uff1b\u7ed3\u679c\u591a\u65f6\u7528 page \u7ffb\u9875\u3002", "custom search description"} {
		if _, err := pg.Exec(`UPDATE tools SET description=$1 WHERE key='traffic_search'`, old); err != nil {
			t.Fatal(err)
		}
		if err := pg.SetSetting(hostFlag, "false"); err != nil {
			t.Fatal(err)
		}
		s.seedFindingWorkflowTools()
		got, err := pg.GetTool("traffic_search")
		if err != nil {
			t.Fatal(err)
		}
		want := traffic.TrafficSearchDescription
		if old == "custom search description" {
			want = old
		}
		if got.Description != want {
			t.Fatalf("search migration got %q, want %q", got.Description, want)
		}
	}
	for _, old := range []string{"\u4e0a\u9762\u521a\u6709\u4e00\u4e2a\u6f0f\u6d1e\u88ab report_finding \u767b\u8bb0\u3002\u8bf7\u4ece\u89e6\u53d1\u4e0a\u4e0b\u6587\u91cc\u53d6\u51fa finding_id\uff08\u5de5\u5177\u8fd4\u56de \"finding recorded: <id>\" \u91cc\u7684\u6570\u5b57\uff09\u4e0e\u4efb\u52a1 id\uff0c\u6309\u4f60\u7684\u804c\u8d23\u64b0\u5199\u8be5\u6f0f\u6d1e\u7684\u8be6\u7ec6\u62a5\u544a\uff0c\u6700\u540e\u8c03\u7528 update_finding_report(finding_id, report) \u4fdd\u5b58\u3002", "\u4e0a\u9762\u521a\u6709\u4e00\u4e2a\u6f0f\u6d1e\u88ab report_finding \u767b\u8bb0\u3002\u8bf7\u8bfb\u53d6\u8fd4\u56de JSON \u7684 finding_id\uff08\u72ec\u7acb\u6f0f\u6d1e\u8bb0\u5f55 ID\uff09\u4e0e finding_node_id\uff08\u63a2\u7d22\u8282\u70b9 ID\uff09\uff0c\u5148\u7528 get_finding_traffic(finding_id) \u8bfb\u53d6\u5f53\u524d\u8bc1\u636e\u6e05\u5355\u53ca\u5176 version\uff08\u7a7a\u6e05\u5355\u662f\u6b63\u5e38\u60c5\u51b5\uff0c\u7167\u5e38\u5199\u62a5\u544a\uff09\uff1b\u82e5\u8fd0\u884c\u6307\u5f15\u542f\u7528\u81ea\u52a8\u7ed1\u5b9a\uff0c\u5728\u8bfb\u53d6\u524d\u5148\u6838\u5b9e\u5e76\u5173\u8054\u672c\u6b21\u6f0f\u6d1e\u7684\u6d41\u91cf\u3002\u8282\u70b9\u8be6\u60c5\u4f7f\u7528 finding_node_id\u3002\u6700\u540e\u8c03\u7528 update_finding_report(finding_id=finding_node_id, report, evidence_version=\u5b9e\u9645\u8bfb\u53d6\u7248\u672c) \u4fdd\u5b58\uff0cevidence_version \u5fc5\u987b\u4f20\uff0c\u5426\u5219\u62a5\u544a\u4f1a\u88ab\u6c38\u4e45\u6807\u8bb0\u4e3a\u5f85\u66f4\u65b0\u3002\u4e0d\u8981\u6df7\u7528\u4e24\u79cd\u7f16\u53f7\u3002", "custom reporter instructions"} {
		row, err := pg.CreateTrigger(&db.AgentTrigger{AgentKey: "reporter", OnToolCall: true, ToolCallMessage: old})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = pg.DeleteTrigger(row.ID) })
		if err := pg.SetSetting(reporterFlag, "false"); err != nil {
			t.Fatal(err)
		}
		s.upgradeReporterTriggerMessage()
		rows, err := pg.ListTriggersFor("reporter")
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, got := range rows {
			if got.ID != row.ID {
				continue
			}
			found = true
			want := reporterToolCallMessage
			if old == "custom reporter instructions" {
				want = old
			}
			if got.ToolCallMessage != want {
				t.Fatalf("reporter migration got %q, want %q", got.ToolCallMessage, want)
			}
		}
		if !found {
			t.Fatal("migrated trigger missing")
		}
	}
}
