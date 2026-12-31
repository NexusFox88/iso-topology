package diagnostics

import (
	"testing"
	"unicode/utf8"
)

func TestIndependentBriefAudit(t *testing.T) {
	latin := []RequirementNode{{ID: "a", Label: "Intake"}, {ID: "b", Label: "Collector"}, {ID: "c", Label: "Index"}, {ID: "d", Label: "Alerts"}, {ID: "e", Label: "Logs"}}
	zh := []RequirementNode{{ID: "a", Label: "收件箱"}, {ID: "b", Label: "分拣台"}, {ID: "c", Label: "台账"}, {ID: "d", Label: "复核岗"}, {ID: "e", Label: "档案室"}}
	for _, tc := range []struct {
		brief   string
		nodes   []RequirementNode
		want    string
		blocked bool
	}{
		{"Intake over MQTT to Collector", latin, "ab", false},
		{"Intake sends daily totals to Index", latin, "ac", false},
		{"Intake may send to Index", latin, "", false},
		{"收件箱向台账推送数据，给分拣台发 signal，向档案室发 note", zh, "ac ab ae", false},
		{"收件箱从台账读取状态", zh, "ac", false},
		{"收件箱从台账收到报价", zh, "", false},
		{"收件箱经 UDP 到台账", zh, "ac", false},
		{"收件箱把记录发往档案室", zh, "ae", false},
		{"收件箱回 ack 给台账", zh, "ac", false},
		{"收件箱禁止向台账投递", zh, "", false},
		{"Intake → Collector → Index", latin, "ab bc", false},
		{"Intake sends to Collector, then to Index", latin, "ab bc", false},
		{"Intake sends to Collector, Index, Alerts and Logs", latin, "ab ac ad ae", false},
		{"Collector, Index, Alerts and Logs. Intake sends to the first four.", latin, "ab ac ad ae", false},
		{"Intake calls Collector. Collector calls Intake.", latin, "ab ba", false},
		{"Intake calls Collector and Index calls Alerts", latin, "ab cd", false},
		{"收件箱调用分拣台和台账调用复核岗", zh, "ab cd", false},
		{"Intake -> Collector and Index", latin, "ab ac", false},
		{"Intake without Collector", latin, "", false},
		{"Intake, Collector", latin, "", false},
		{"Intake calls it", latin, "", true},
		{"Intake calls Collector if available", latin, "", true},
		{"Never connect Intake to Collector", latin, "", true},
		{"Intake calls Collector. 2 links", latin, "ab", true},
		{"收件箱到分拣台，再到台账", zh, "ab bc", false},
		{"📎。\n收件箱发往分拣台，最后写入台账。", zh, "ab bc", false},
		{"收件箱分发给分拣台、台账、复核岗和档案室。", zh, "ab ac ad ae", false},
		{"分拣台、台账、复核岗、档案室，收件箱分发给前四个。", zh, "ab ac ad ae", false},
		{"收件箱调用分拣台。分拣台调用收件箱", zh, "ab ba", false},
		{"收件箱→分拣台和台账", zh, "ab ac", false},
		{"收件箱不需要分拣台", zh, "", false},
		{"收件箱、分拣台", zh, "", false},
		{"收件箱连接到它", zh, "", true},
		{"如果在线，收件箱到分拣台", zh, "", true},
		{"禁止收件箱到分拣台", zh, "", true},
		{"收件箱到分拣台。2 条线", zh, "ab", true},
	} {
		t.Run(tc.brief, func(t *testing.T) {
			q := Requirements{Nodes: tc.nodes}
			a := AuditBrief(tc.brief, &q)
			got := ""
			for i, e := range q.Edges {
				if i > 0 {
					got += " "
				}
				got += e.From + e.To
			}
			if got != tc.want || (len(a.Unresolved) > 0) != tc.blocked {
				t.Fatalf("got %q, unresolved %v", got, a.Unresolved)
			}
			for _, e := range a.Spans {
				v := tc.brief[e.Start:e.End]
				if !utf8.ValidString(v) || digestText(v) != e.Digest || !e.Inferred {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestMessageFlowRequiresReceiver(t *testing.T) {
	nodes := []RequirementNode{{ID: "a", Label: "Meter"}, {ID: "b", Label: "Channel"}, {ID: "c", Label: "Archiver"}}
	for _, s := range []string{"Meter 向 Channel 发读数事件，Archiver 消费。", "Meter publishes events to Channel, Archiver subscribes."} {
		q := Requirements{Nodes: nodes, Edges: []RequirementEdge{{From: "a", To: "b"}}}
		audit := AuditBrief(s, &q)
		if len(audit.Unresolved) > 0 || len(q.Edges) != 2 || q.Edges[1].From != "b" || q.Edges[1].To != "c" {
			t.Fatal(s, audit, q.Edges)
		}
		q.Edges[1] = RequirementEdge{From: "c", To: "b"}
		if len(AuditBrief(s, &q).Unresolved) == 0 || len(q.Edges) != 2 {
			t.Fatal("silent direction change", q)
		}
	}
	q := Requirements{Nodes: nodes}
	AuditBrief("Meter sends events to Channel, Archiver polls Channel.", &q)
	if len(q.Edges) != 1 {
		t.Fatal("a pull is not an implied push", q)
	}
}

func TestBriefMembershipAndAmbiguity(t *testing.T) {
	for _, tc := range []struct {
		text, parent string
		blocked      bool
	}{
		{"采集区 Reader 经 MQTT 到 Broker。处理组里有 Mapper、Filter，Broker 分发给前两个组件。", "process", true},
		{"采集区 Reader 经 MQTT 到 Broker。处理组里有 Mapper、Filter，Broker 分发给前两个组件。", "input", false},
		{"采集区 Reader 经 MQTT 到 Broker。处理组里有 Mapper、Broker 和 Filter。", "process", false},
		{"采集区 Reader 经 MQTT 到 Broker。", "process", false},
		{"处理组包括 Mapper、Broker 和 Filter。", "input", true},
		{"Reader 发给 Sink。", "input", true},
	} {
		q := Requirements{Nodes: []RequirementNode{
			{ID: "input", Label: "采集区"}, {ID: "process", Label: "处理组"},
			{ID: "r", Label: "Reader", Parent: "input"}, {ID: "b", Label: "Broker", Parent: tc.parent},
			{ID: "m", Label: "Mapper", Parent: "process"}, {ID: "f", Label: "Filter", Parent: "process"},
			{ID: "one", Label: "Sink"}, {ID: "two", Label: "Sink"},
		}}
		a := AuditBrief(tc.text, &q)
		if (len(a.Unresolved) > 0) != tc.blocked {
			t.Errorf("%s %s: %v", tc.text, tc.parent, a.Unresolved)
		}
	}
}

func TestBriefLiteralPayloadLabel(t *testing.T) {
	for _, tc := range []struct {
		text, label string
		bad         bool
	}{
		{"A 向 B 发 daily totals。", "send daily totals", true},
		{"A 回 totals 给 B。", "return totals", true},
		{"A 发 daily totals 给 B。", "daily totals", false},
		{"A 发 send notification 给 B。", "send notification", false},
		{"A 发报告给 B。", "send report", false},
	} {
		q := Requirements{Nodes: []RequirementNode{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, Edges: []RequirementEdge{{From: "a", To: "b", Label: tc.label}}}
		got := AuditBrief(tc.text, &q)
		if (len(got.Unresolved) > 0) != tc.bad {
			t.Fatal(tc, got.Unresolved)
		}
	}
}
