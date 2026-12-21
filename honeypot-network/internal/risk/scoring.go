/*
©AngelaMos | 2026

Package risk scores observable honeypot behavior with explicit, configurable
rules. Scores describe activity observed at a source address, not a person's
identity or intent.
*/
package risk

import (
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/CarterPerez-dev/hive/pkg/types"
)

const (
	authWindow     = 5 * time.Minute
	activityWindow = time.Minute
	stateTTL       = 15 * time.Minute
)

// Rules contains additive points for directly observable indicators.
// Defaults are intentionally transparent and can be overridden in hive.yml.
type Rules struct {
	AuthenticationFailure  int `yaml:"authentication_failure" json:"authentication_failure"`
	RepeatedAuthentication int `yaml:"repeated_authentication" json:"repeated_authentication"`
	Scan                   int `yaml:"scan" json:"scan"`
	ExploitAttempt         int `yaml:"exploit_attempt" json:"exploit_attempt"`
	SuspiciousCommand      int `yaml:"suspicious_command" json:"suspicious_command"`
	RapidActivity          int `yaml:"rapid_activity" json:"rapid_activity"`
	MultiService           int `yaml:"multi_service" json:"multi_service"`
}

func DefaultRules() Rules {
	return Rules{
		AuthenticationFailure:  20,
		RepeatedAuthentication: 20,
		Scan:                   15,
		ExploitAttempt:         35,
		SuspiciousCommand:      25,
		RapidActivity:          10,
		MultiService:           15,
	}
}

type Result struct {
	Score    int      `json:"score"`
	Severity string   `json:"severity"`
	Reasons  []string `json:"reasons"`
}

type sourceState struct {
	authFailures []time.Time
	activity     []time.Time
	services     map[types.ServiceType]time.Time
	lastSeen     time.Time
}

type Engine struct {
	mu     sync.Mutex
	rules  Rules
	byIP   map[string]*sourceState
	checks uint64
}

func NewEngine(rules Rules) *Engine {
	return &Engine{rules: rules, byIP: make(map[string]*sourceState)}
}

func (e *Engine) Rules() Rules { return e.rules }

// Evaluate applies event rules and short-window indicators for the same
// source IP. The caller owns the event, so score fields are set in place.
func (e *Engine) Evaluate(ev *types.Event) Result {
	now := ev.Timestamp
	if now.IsZero() {
		now = time.Now().UTC()
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	state := e.byIP[ev.SourceIP]
	trackSource := ev.SourceIP != ""
	if state == nil {
		state = &sourceState{services: make(map[types.ServiceType]time.Time)}
		if trackSource {
			e.byIP[ev.SourceIP] = state
		}
	}
	if now.After(state.lastSeen) {
		state.lastSeen = now
	}
	if trackSource {
		state.activity = prune(state.activity, now, activityWindow)
		state.authFailures = prune(state.authFailures, now, authWindow)
	}
	for service, seen := range state.services {
		if now.Sub(seen) > activityWindow {
			delete(state.services, service)
		}
	}
	if trackSource {
		state.activity = append(state.activity, now)
		state.services[ev.ServiceType] = now
	}

	points := 0
	var reasons []string
	add := func(weight int, reason string) {
		if weight <= 0 {
			return
		}
		points += weight
		reasons = append(reasons, reason)
	}

	switch ev.EventType {
	case types.EventLoginFailed:
		add(e.rules.AuthenticationFailure, "failed authentication observed")
		if trackSource {
			state.authFailures = append(state.authFailures, now)
		}
		if len(state.authFailures) >= 5 {
			add(e.rules.RepeatedAuthentication, "5 or more failed authentications within 5 minutes")
		}
	case types.EventScan:
		add(e.rules.Scan, "scan or probe activity observed")
	case types.EventExploit:
		add(e.rules.ExploitAttempt, "exploit attempt classified by the honeypot")
	case types.EventCommand:
		if isSuspiciousCommand(ev.ServiceData) {
			add(e.rules.SuspiciousCommand, "command matched a configured suspicious activity pattern")
		}
	}

	if len(state.activity) >= 5 {
		add(e.rules.RapidActivity, "5 or more events from this source within 1 minute")
	}
	if len(state.services) >= 3 {
		add(e.rules.MultiService, "3 or more services contacted by this source within 1 minute")
	}

	if points > 100 {
		points = 100
	}
	result := Result{Score: points, Severity: severity(points), Reasons: reasons}
	ev.RiskScore = result.Score
	ev.Severity = result.Severity
	ev.RiskReasons = append([]string(nil), result.Reasons...)

	e.checks++
	if e.checks%1024 == 0 {
		for ip, source := range e.byIP {
			if now.Sub(source.lastSeen) > stateTTL {
				delete(e.byIP, ip)
			}
		}
	}
	return result
}

func severity(score int) string {
	switch {
	case score >= 70:
		return "critical"
	case score >= 45:
		return "high"
	case score >= 20:
		return "medium"
	default:
		return "low"
	}
}

func prune(times []time.Time, now time.Time, window time.Duration) []time.Time {
	kept := times[:0]
	for _, t := range times {
		delta := now.Sub(t)
		if delta <= window && delta >= -window {
			kept = append(kept, t)
		}
	}
	return kept
}

func isSuspiciousCommand(raw json.RawMessage) bool {
	var data map[string]interface{}
	if len(raw) == 0 || json.Unmarshal(raw, &data) != nil {
		return false
	}
	command, _ := data["command"].(string)
	command = strings.ToLower(command)
	for _, marker := range []string{
		"wget ", "curl ", "chmod +x", "/etc/shadow", "crontab", "xmrig", "stratum+tcp",
	} {
		if strings.Contains(command, marker) {
			return true
		}
	}
	return false
}
