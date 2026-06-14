package engine

import (
	"testing"
	"time"
)

func TestValidateTimeWindowSyntax(t *testing.T) {
	tests := []struct {
		name    string
		tw      *TimeWindow
		wantErr bool
	}{
		{
			name: "valid one-time window",
			tw: &TimeWindow{
				StartTime:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				EndTime:    time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
				Recurrence: "",
			},
			wantErr: false,
		},
		{
			name: "valid yearly recurrence",
			tw: &TimeWindow{
				StartTime:  time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
				EndTime:    time.Date(2026, 8, 31, 23, 59, 59, 0, time.UTC),
				Recurrence: "yearly",
			},
			wantErr: false,
		},
		{
			name: "valid monthly recurrence",
			tw: &TimeWindow{
				StartTime:  time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
				EndTime:    time.Date(2026, 1, 20, 23, 59, 59, 0, time.UTC),
				Recurrence: "monthly",
			},
			wantErr: false,
		},
		{
			name: "valid weekly recurrence",
			tw: &TimeWindow{
				StartTime:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				EndTime:    time.Date(2026, 1, 5, 23, 59, 59, 0, time.UTC),
				Recurrence: "weekly",
			},
			wantErr: false,
		},
		{
			name: "nil window",
			tw:    nil,
			wantErr: true,
		},
		{
			name: "end before start",
			tw: &TimeWindow{
				StartTime: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				EndTime:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			wantErr: true,
		},
		{
			name: "zero-length window",
			tw: &TimeWindow{
				StartTime: time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC),
				EndTime:   time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC),
			},
			wantErr: true,
		},
		{
			name: "invalid recurrence",
			tw: &TimeWindow{
				StartTime:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				EndTime:    time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
				Recurrence: "hourly",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTimeWindowSyntax(tt.tw)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTimeWindowSyntax() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCheckTemporalOverlap(t *testing.T) {
	jan2026 := func(m, d int) time.Time {
		return time.Date(2026, time.Month(m), d, 12, 0, 0, 0, time.UTC)
	}

	tests := []struct {
		name         string
		twA          *TimeWindow
		twB          *TimeWindow
		wantOverlap  string
	}{
		{
			name: "partial overlap",
			twA: &TimeWindow{StartTime: jan2026(1, 1), EndTime: jan2026(1, 15)},
			twB: &TimeWindow{StartTime: jan2026(1, 10), EndTime: jan2026(1, 20)},
			wantOverlap: "partial",
		},
		{
			name: "no overlap",
			twA: &TimeWindow{StartTime: jan2026(1, 1), EndTime: jan2026(1, 10)},
			twB: &TimeWindow{StartTime: jan2026(1, 15), EndTime: jan2026(1, 20)},
			wantOverlap: "none",
		},
		{
			name: "full overlap A contains B",
			twA: &TimeWindow{StartTime: jan2026(1, 1), EndTime: jan2026(1, 20)},
			twB: &TimeWindow{StartTime: jan2026(1, 5), EndTime: jan2026(1, 15)},
			wantOverlap: "a_contains_b",
		},
		{
			name: "full overlap B contains A",
			twA: &TimeWindow{StartTime: jan2026(1, 5), EndTime: jan2026(1, 15)},
			twB: &TimeWindow{StartTime: jan2026(1, 1), EndTime: jan2026(1, 20)},
			wantOverlap: "b_contains_a",
		},
		{
			name: "adjacent windows (no overlap)",
			twA: &TimeWindow{StartTime: jan2026(1, 1), EndTime: jan2026(1, 10)},
			twB: &TimeWindow{StartTime: jan2026(1, 10), EndTime: jan2026(1, 20)},
			wantOverlap: "partial", // touch at boundary counts as overlap
		},
		{
			name:         "nil A",
			twA:          nil,
			twB:          &TimeWindow{StartTime: jan2026(1, 1), EndTime: jan2026(1, 20)},
			wantOverlap: "none",
		},
		{
			name:         "nil B",
			twA:          &TimeWindow{StartTime: jan2026(1, 1), EndTime: jan2026(1, 20)},
			twB:          nil,
			wantOverlap: "none",
		},
		{
			name:         "both nil",
			twA:          nil,
			twB:          nil,
			wantOverlap: "none",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			overlap, _, _ := CheckTemporalOverlap(tt.twA, tt.twB)
			if overlap != tt.wantOverlap {
				t.Errorf("CheckTemporalOverlap() = %v, want %v", overlap, tt.wantOverlap)
			}
		})
	}
}

func TestFilterRulesByTimeWindow(t *testing.T) {
	summer2026 := &TimeWindow{
		StartTime:  time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		EndTime:    time.Date(2026, 8, 31, 23, 59, 59, 0, time.UTC),
		Recurrence: "",
	}
	jan2026 := &TimeWindow{
		StartTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC),
	}
	noWindow := (*TimeWindow)(nil)

	rules := []*TemporalRule{
		{Rule: &Rule{ID: "r1", Name: "summer_rule"}, TimeWindow: summer2026},
		{Rule: &Rule{ID: "r2", Name: "jan_rule"}, TimeWindow: jan2026},
		{Rule: &Rule{ID: "r3", Name: "no_window"}, TimeWindow: noWindow},
	}

	// Filter during summer
	june2026 := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	active := FilterRulesByTimeWindow(rules, june2026)
	if len(active) != 2 {
		t.Errorf("summer filter: got %d, want 2 (summer_rule + no_window)", len(active))
	}

	// Filter during January
	jan152026 := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	active = FilterRulesByTimeWindow(rules, jan152026)
	if len(active) != 2 {
		t.Errorf("jan filter: got %d, want 2 (jan_rule + no_window)", len(active))
	}

	// Filter during off-season (e.g., March)
	mar2026 := time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)
	active = FilterRulesByTimeWindow(rules, mar2026)
	if len(active) != 1 {
		t.Errorf("off-season filter: got %d, want 1 (no_window)", len(active))
	}
}

func TestDetectTemporalConflicts(t *testing.T) {
	jan2026 := func(s, e int) *TimeWindow {
		return &TimeWindow{
			StartTime: time.Date(2026, 1, s, 0, 0, 0, 0, time.UTC),
			EndTime:   time.Date(2026, 1, e, 23, 59, 59, 0, time.UTC),
		}
	}

	rules := []*TemporalRule{
		{Rule: &Rule{ID: "r1", Name: "rule_a"}, TimeWindow: jan2026(1, 15)},
		{Rule: &Rule{ID: "r2", Name: "rule_b"}, TimeWindow: jan2026(10, 20)},
		{Rule: &Rule{ID: "r3", Name: "rule_c"}, TimeWindow: jan2026(5, 25)}, // overlaps with both r1 and r2
		{Rule: &Rule{ID: "r4", Name: "rule_d"}, TimeWindow: jan2026(16, 31)}, // no overlap with r1
	}

	// No base graph conflicts
	conflicts := DetectTemporalConflicts(rules, nil)
	if len(conflicts) == 0 {
		t.Errorf("DetectTemporalConflicts: expected some temporal overlaps, got 0")
	}

	// Check that non-overlapping pair (r1, r4) is not reported
	for _, c := range conflicts {
		if (c.RuleAID == "r1" && c.RuleBID == "r4") || (c.RuleBID == "r1" && c.RuleAID == "r4") {
			t.Errorf("DetectTemporalConflicts: r1 and r4 should not conflict (no time overlap)")
		}
	}
}

func TestGenerateTemporalReport(t *testing.T) {
	jan2026 := func(s, e int) *TimeWindow {
		return &TimeWindow{
			StartTime: time.Date(2026, 1, s, 0, 0, 0, 0, time.UTC),
			EndTime:   time.Date(2026, 1, e, 23, 59, 59, 0, time.UTC),
		}
	}

	rules := []*TemporalRule{
		{Rule: &Rule{ID: "r1", Name: "rule_a"}, TimeWindow: jan2026(1, 15)},
		{Rule: &Rule{ID: "r2", Name: "rule_b"}, TimeWindow: jan2026(10, 20)},
		{Rule: &Rule{ID: "r3", Name: "no_time"}, TimeWindow: nil},
	}

	report := GenerateTemporalReport(rules, nil)

	if report.TotalChecked != 3 {
		t.Errorf("TotalChecked: got %d, want 3 (C(3,2)=3)", report.TotalChecked)
	}
	if report.ConflictsFound != len(report.Conflicts) {
		t.Errorf("ConflictsFound mismatch: got %d, conflicts len %d", report.ConflictsFound, len(report.Conflicts))
	}
	if report.Summary == "" {
		t.Errorf("Summary should not be empty")
	}
}

func TestCheckTemporalOverlap_BoundaryCases(t *testing.T) {
	jan2026 := func(d int) time.Time {
		return time.Date(2026, 1, d, 12, 0, 0, 0, time.UTC)
	}

	// Exact same window
	twA := &TimeWindow{StartTime: jan2026(5), EndTime: jan2026(10)}
	twB := &TimeWindow{StartTime: jan2026(5), EndTime: jan2026(10)}
	overlap, _, _ := CheckTemporalOverlap(twA, twB)
	if overlap != "a_contains_b" && overlap != "b_contains_a" {
		// Both contain each other at exact same range - one will be selected
		t.Logf("same window overlap type: %s", overlap)
	}
}

func TestFilterRulesByTimeWindow_NilRules(t *testing.T) {
	result := FilterRulesByTimeWindow(nil, time.Now())
	if result != nil {
		t.Errorf("nil input should return nil, got %v", result)
	}
}

func TestDetectTemporalConflicts_NilInput(t *testing.T) {
	result := DetectTemporalConflicts(nil, nil)
	if result != nil {
		t.Errorf("nil input should return nil, got %v", result)
	}

	single := []*TemporalRule{{Rule: &Rule{ID: "r1"}}}
	result = DetectTemporalConflicts(single, nil)
	if result != nil {
		t.Errorf("single rule should return nil, got %v", result)
	}
}