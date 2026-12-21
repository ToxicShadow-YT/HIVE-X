package store

import (
	"strings"
	"testing"
	"time"

	"github.com/CarterPerez-dev/hive/pkg/types"
)

func TestCorrelationWindowStartUsesConfiguredUTCBucket(t *testing.T) {
	first := time.Date(2026, 6, 8, 12, 9, 59, 0, time.FixedZone("offset", 2*60*60))
	second := first.Add(time.Second)
	window := int64(10 * 60)
	if got, want := correlationWindowStart(first, window), time.Date(2026, 6, 8, 10, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("first event bucket = %s, want %s", got, want)
	}
	if got, want := correlationWindowStart(second, window), time.Date(2026, 6, 8, 10, 10, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("boundary event bucket = %s, want %s", got, want)
	}
}

func TestCorrelationEvidenceStatesOnlyObservedBasis(t *testing.T) {
	group := &types.CorrelationGroup{Services: []string{"ssh", "http", "ftp"}, WindowSeconds: 900}
	evidence := strings.Join(correlationEvidence(group), " ")
	for _, phrase := range []string{"same observed source IP", "900-second UTC window", "3 distinct"} {
		if !strings.Contains(evidence, phrase) {
			t.Errorf("evidence %q does not contain %q", evidence, phrase)
		}
	}
}
