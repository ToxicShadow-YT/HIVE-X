package risk

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/CarterPerez-dev/hive/pkg/types"
)

func TestScoreEscalatesWithRepeatedAuthAndMultiService(t *testing.T) {
	engine := NewEngine(DefaultRules())
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var result Result
	for i := 0; i < 5; i++ {
		result = engine.Evaluate(&types.Event{
			Timestamp: base.Add(time.Duration(i) * 5 * time.Second),
			SourceIP:  "192.0.2.10", ServiceType: types.ServiceSSH,
			EventType: types.EventLoginFailed,
		})
	}
	if result.Score != 50 || result.Severity != "high" || len(result.Reasons) != 3 {
		t.Fatalf("unexpected score result: %+v", result)
	}

	for i, service := range []types.ServiceType{types.ServiceHTTP, types.ServiceFTP} {
		result = engine.Evaluate(&types.Event{
			Timestamp: base.Add(30*time.Second + time.Duration(i)*time.Second),
			SourceIP:  "192.0.2.10", ServiceType: service,
			EventType: types.EventConnect,
		})
	}
	if result.Score != 25 || result.Severity != "medium" {
		t.Fatalf("unexpected correlated score result: %+v", result)
	}
}

func TestScoreRulesCanBeConfiguredAndCommandsNeedStructuredEvidence(t *testing.T) {
	rules := DefaultRules()
	rules.ExploitAttempt = 60
	engine := NewEngine(rules)
	ev := &types.Event{
		Timestamp: time.Now().UTC(), SourceIP: "198.51.100.5",
		ServiceType: types.ServiceHTTP, EventType: types.EventExploit,
		ServiceData: json.RawMessage(`{"path":"/admin"}`),
	}
	result := engine.Evaluate(ev)
	if result.Score != 60 || result.Severity != "high" {
		t.Fatalf("expected configured 60 point score, got %+v", result)
	}
	if ev.RiskScore != 60 || ev.Severity != "high" {
		t.Fatalf("event score fields were not set: %+v", ev)
	}

	plain := engine.Evaluate(&types.Event{
		Timestamp: time.Now().UTC(), SourceIP: "198.51.100.6",
		ServiceType: types.ServiceSSH, EventType: types.EventCommand,
		ServiceData: json.RawMessage(`{"command":"ls -la"}`),
	})
	if plain.Score != 0 {
		t.Fatalf("ordinary command should not raise risk: %+v", plain)
	}
}

func TestScoreDoesNotCarryStateAcrossSourceAddresses(t *testing.T) {
	engine := NewEngine(DefaultRules())
	now := time.Now().UTC()
	for i := 0; i < 5; i++ {
		engine.Evaluate(&types.Event{Timestamp: now.Add(time.Duration(i) * time.Second), SourceIP: "192.0.2.1", ServiceType: types.ServiceSSH, EventType: types.EventLoginFailed})
	}
	result := engine.Evaluate(&types.Event{Timestamp: now.Add(10 * time.Second), SourceIP: "192.0.2.2", ServiceType: types.ServiceSSH, EventType: types.EventLoginFailed})
	if result.Score != 20 || len(result.Reasons) != 1 {
		t.Fatalf("source activity leaked across IPs: %+v", result)
	}
}

func TestOutOfOrderWorkerCompletionKeepsWindowEvidence(t *testing.T) {
	engine := NewEngine(DefaultRules())
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// Simulate workers completing events out of timestamp order.
	for _, second := range []int{20, 0, 15, 5, 10} {
		result := engine.Evaluate(&types.Event{
			Timestamp: base.Add(time.Duration(second) * time.Second),
			SourceIP:  "192.0.2.20", ServiceType: types.ServiceSSH,
			EventType: types.EventLoginFailed,
		})
		if second == 0 {
			continue
		}
		if second == 10 && (result.Score < 40 || result.Severity != "high") {
			t.Fatalf("expected window score to retain nearby out-of-order events: %+v", result)
		}
	}
}
