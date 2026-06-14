package engine

import (
	"fmt"
	"strings"
	"time"
)

// TemporalRule wraps a Rule with an optional time window for seasonal rules
type TemporalRule struct {
	Rule       *Rule      `json:"rule"`
	TimeWindow *TimeWindow `json:"time_window,omitempty"`
}

// TimeWindow defines an active time interval for a rule
type TimeWindow struct {
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	Recurrence string    `json:"recurrence,omitempty"` // e.g., "yearly", "monthly", "weekly", "" for one-time
}

// TemporalConflict represents a conflict between rules due to overlapping time windows
type TemporalConflict struct {
	RuleAID       string        `json:"rule_a_id"`
	RuleAName     string        `json:"rule_a_name"`
	RuleATime     *TimeWindow   `json:"rule_a_time"`
	RuleBID       string        `json:"rule_b_id"`
	RuleBName     string        `json:"rule_b_name"`
	RuleBTime     *TimeWindow   `json:"rule_b_time"`
	OverlapType  string        `json:"overlap_type"` // "full", "partial", "nested"
	Severity      string        `json:"severity"`    // "high", "medium", "low"
	Description   string        `json:"description"`
	OverlapStart  time.Time     `json:"overlap_start"`
	OverlapEnd    time.Time     `json:"overlap_end"`
}

// TemporalReport contains all time-related conflicts across the rule set
type TemporalReport struct {
	Conflicts       []TemporalConflict `json:"conflicts"`
	TotalChecked    int               `json:"total_checked_pairs"`
	ConflictsFound  int               `json:"conflicts_found"`
	Summary         string            `json:"summary"`
}

// ValidateTimeWindowSyntax checks whether a time window is logically valid
func ValidateTimeWindowSyntax(tw *TimeWindow) error {
	if tw == nil {
		return fmt.Errorf("time window is nil")
	}
	if tw.EndTime.Before(tw.StartTime) {
		return fmt.Errorf("end_time (%v) cannot be before start_time (%v)", tw.EndTime, tw.StartTime)
	}
	if tw.EndTime.Equal(tw.StartTime) {
		return fmt.Errorf("end_time cannot equal start_time (zero-length window)")
	}
	// Check recurrence syntax
	if tw.Recurrence != "" {
		validRecurrences := map[string]bool{
			"yearly": true, "monthly": true, "weekly": true, "daily": true,
		}
		if !validRecurrences[strings.ToLower(tw.Recurrence)] {
			return fmt.Errorf("invalid recurrence value: %q (allowed: yearly, monthly, weekly, daily)", tw.Recurrence)
		}
	}
	return nil
}

// CheckTemporalOverlap determines whether two time windows overlap
// Returns overlap type: "none", "full", "partial", "a_contains_b", "b_contains_a"
func CheckTemporalOverlap(twA, twB *TimeWindow) (string, time.Time, time.Time) {
	if twA == nil || twB == nil {
		return "none", time.Time{}, time.Time{}
	}

	latestStart := twA.StartTime
	if twB.StartTime.After(latestStart) {
		latestStart = twB.StartTime
	}

	earliestEnd := twA.EndTime
	if twB.EndTime.Before(earliestEnd) {
		earliestEnd = twB.EndTime
	}

	if latestStart.After(earliestEnd) {
		return "none", time.Time{}, time.Time{}
	}

	if latestStart.Equal(earliestEnd) {
		return "partial", latestStart, earliestEnd
	}

	// Check containment
	if twA.StartTime.Before(twB.StartTime) && twA.EndTime.After(twB.EndTime) {
		return "a_contains_b", latestStart, earliestEnd
	}
	if twB.StartTime.Before(twA.StartTime) && twB.EndTime.After(twA.EndTime) {
		return "b_contains_a", latestStart, earliestEnd
	}

	return "partial", latestStart, earliestEnd
}

// FilterRulesByTimeWindow returns only the rules that are active at the given timestamp
func FilterRulesByTimeWindow(rules []*TemporalRule, timestamp time.Time) []*TemporalRule {
	if rules == nil {
		return nil
	}
	active := make([]*TemporalRule, 0, len(rules))
	for _, tr := range rules {
		if tr.TimeWindow == nil {
			// No time restriction; always active
			active = append(active, tr)
			continue
		}
		if isActiveAt(tr.TimeWindow, timestamp) {
			active = append(active, tr)
		}
	}
	return active
}

// isActiveAt checks if a time window covers the given timestamp
func isActiveAt(tw *TimeWindow, t time.Time) bool {
	if tw == nil {
		return true
	}
	// For recurring windows, we need to check if the pattern contains the target time
	if tw.Recurrence != "" {
		return checkRecurrence(tw, t)
	}
	// One-time window: direct range check
	return (t.Equal(tw.StartTime) || t.After(tw.StartTime)) &&
		(t.Equal(tw.EndTime) || t.Before(tw.EndTime))
}

// checkRecurrence checks if a recurring time window pattern covers target time t
func checkRecurrence(tw *TimeWindow, t time.Time) bool {
	switch strings.ToLower(tw.Recurrence) {
	case "yearly":
		// Same month/day in StartTime applies; check if t is within the month/day bounds
		_, sm, sd := tw.StartTime.Date()
		_, em, ed := tw.EndTime.Date()
		_, tm, td := t.Date()
		if sm == tm && em == tm {
			// Same month; check day range
			return td >= sd && td <= ed
		}
		if sm == tm && em != tm {
			// Starts in this month
			return td >= sd
		}
		if em == tm && sm != tm {
			// Ends in this month
			return td <= ed
		}
		return false
	case "monthly":
		// Same day of month
		_, _, sd := tw.StartTime.Date()
		_, _, ed := tw.EndTime.Date()
		_, _, td := t.Date()
		return td >= sd && td <= ed
	case "weekly":
		// Same day of week
		startWeekday := int(tw.StartTime.Weekday())
		endWeekday := int(tw.EndTime.Weekday())
		tWeekday := int(t.Weekday())
		if startWeekday <= endWeekday {
			return tWeekday >= startWeekday && tWeekday <= endWeekday
		}
		// Wraps around week boundary (e.g., Sat to Tue)
		return tWeekday >= startWeekday || tWeekday <= endWeekday
	case "daily":
		return true
	default:
		return false
	}
}

// DetectTemporalConflicts detects rules with overlapping time windows that also have graph conflicts
func DetectTemporalConflicts(temporalRules []*TemporalRule, baseGraphConflicts []*Conflict) []TemporalConflict {
	if temporalRules == nil || len(temporalRules) < 2 {
		return nil
	}

	conflicts := make([]TemporalConflict, 0)
	n := len(temporalRules)

	// Build a map of rule ID -> base conflict pairs for quick lookup
	conflictPairs := make(map[string]map[string]bool)
	for _, bc := range baseGraphConflicts {
		if bc.RuleAID != "" && bc.RuleBID != "" {
			if conflictPairs[bc.RuleAID] == nil {
				conflictPairs[bc.RuleAID] = make(map[string]bool)
			}
			if conflictPairs[bc.RuleBID] == nil {
				conflictPairs[bc.RuleBID] = make(map[string]bool)
			}
			conflictPairs[bc.RuleAID][bc.RuleBID] = true
			conflictPairs[bc.RuleBID][bc.RuleAID] = true
		}
	}

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			trA := temporalRules[i]
			trB := temporalRules[j]

			if trA.TimeWindow == nil || trB.TimeWindow == nil {
				// If either has no time window, they can coexist temporally
				continue
			}

			overlapType, ovStart, ovEnd := CheckTemporalOverlap(trA.TimeWindow, trB.TimeWindow)
			if overlapType == "none" {
				continue
			}

			// Determine severity based on overlap type and whether there's a base graph conflict
			severity := "low"
			desc := ""
			if overlapType == "full" || overlapType == "a_contains_b" || overlapType == "b_contains_a" {
				severity = "high"
				desc = fmt.Sprintf("规则「%s」与「%s」时间窗口完全重叠", trA.Rule.Name, trB.Rule.Name)
			} else {
				severity = "medium"
				desc = fmt.Sprintf("规则「%s」与「%s」时间窗口部分重叠（%v - %v）",
					trA.Rule.Name, trB.Rule.Name, ovStart.Format("2006-01-02"), ovEnd.Format("2006-01-02"))
			}

			// Check if these rules also have graph-level conflicts
			if conflictPairs[trA.Rule.ID] != nil && conflictPairs[trA.Rule.ID][trB.Rule.ID] {
				desc += "（且存在图结构冲突）"
				severity = "high"
			}

			conflicts = append(conflicts, TemporalConflict{
				RuleAID:      trA.Rule.ID,
				RuleAName:    trA.Rule.Name,
				RuleATime:    trA.TimeWindow,
				RuleBID:      trB.Rule.ID,
				RuleBName:    trB.Rule.Name,
				RuleBTime:    trB.TimeWindow,
				OverlapType:  overlapType,
				Severity:     severity,
				Description:  desc,
				OverlapStart: ovStart,
				OverlapEnd:   ovEnd,
			})
		}
	}

	return conflicts
}

// GenerateTemporalReport creates a summary report of all temporal conflicts
func GenerateTemporalReport(temporalRules []*TemporalRule, baseGraphConflicts []*Conflict) *TemporalReport {
	conflicts := DetectTemporalConflicts(temporalRules, baseGraphConflicts)

	// Count checked pairs
	n := len(temporalRules)
	totalChecked := 0
	if n > 1 {
		totalChecked = n*(n-1)/2
	}

	report := &TemporalReport{
		Conflicts:      conflicts,
		TotalChecked:   totalChecked,
		ConflictsFound: len(conflicts),
	}

	// Build summary
	highCount := 0
	medCount := 0
	lowCount := 0
	for _, c := range conflicts {
		switch c.Severity {
		case "high":
			highCount++
		case "medium":
			medCount++
		case "low":
			lowCount++
		}
	}

	report.Summary = fmt.Sprintf(
		"共检测 %d 对规则的时间窗口冲突（总计 %d 对）；高危 %d 起，中危 %d 起，低危 %d 起",
		len(conflicts), totalChecked, highCount, medCount, lowCount,
	)

	return report
}