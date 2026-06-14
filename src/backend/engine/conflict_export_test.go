package engine

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestConflictReportToJSON_Output(t *testing.T) {
	report := &ConflictReport{
		Conflicts: []Conflict{
			{
				Type:        ConflictTypeCycle,
				RuleAID:     "rule-A",
				RuleBID:     "rule-B",
				Severity:    SeverityHigh,
				Description: "cycle detected: A -> B -> A",
			},
			{
				Type:        ConflictTypeInclusion,
				RuleAID:     "rule-C",
				RuleBID:     "rule-D",
				Severity:    SeverityMedium,
				Description: "rule C is a strict subset of rule D",
			},
		},
		Summary:           "2 conflicts found",
		AffectedRules:     []string{"rule-A", "rule-B", "rule-C", "rule-D"},
		TotalCheckedPairs: 6,
	}

	data, err := ConflictReportToJSON(report)
	if err != nil {
		t.Fatalf("ConflictReportToJSON failed: %v", err)
	}

	// Verify valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v\nOutput: %s", err, string(data))
	}

	// Verify key fields exist
	if _, ok := parsed["conflicts"]; !ok {
		t.Fatal("missing 'conflicts' field in JSON output")
	}
	if _, ok := parsed["summary"]; !ok {
		t.Fatal("missing 'summary' field in JSON output")
	}
	if _, ok := parsed["affected_rules"]; !ok {
		t.Fatal("missing 'affected_rules' field in JSON output")
	}
	if _, ok := parsed["total_checked_pairs"]; !ok {
		t.Fatal("missing 'total_checked_pairs' field in JSON output")
	}
	if _, ok := parsed["generated_at"]; !ok {
		t.Fatal("missing 'generated_at' field in JSON output")
	}

	// Verify conflicts array
	conflicts, ok := parsed["conflicts"].([]interface{})
	if !ok {
		t.Fatal("conflicts field is not an array")
	}
	if len(conflicts) != 2 {
		t.Fatalf("expected 2 conflicts, got %d", len(conflicts))
	}
}

func TestConflictReportToCSV_Output(t *testing.T) {
	report := &ConflictReport{
		Conflicts: []Conflict{
			{
				Type:        ConflictTypeRedundancy,
				RuleAID:     "rule-X",
				RuleBID:     "rule-Y",
				Severity:    SeverityLow,
				Description: "identical node sets",
			},
		},
		AffectedRules:     []string{"rule-X", "rule-Y"},
		TotalCheckedPairs: 1,
	}

	data, err := ConflictReportToCSV(report)
	if err != nil {
		t.Fatalf("ConflictReportToCSV failed: %v", err)
	}

	output := string(data)
	lines := strings.Split(strings.TrimSpace(output), "\n")

	// Should have header + 1 data row
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines, got %d", len(lines))
	}

	// Verify header
	if !strings.Contains(lines[0], "type") || !strings.Contains(lines[0], "rule_a_id") {
		t.Fatalf("CSV header is invalid: %s", lines[0])
	}

	// Verify data row contains our conflict type
	if !strings.Contains(lines[1], "redundancy_conflict") {
		t.Fatalf("CSV data row missing conflict type: %s", lines[1])
	}
	if !strings.Contains(lines[1], "rule-X") {
		t.Fatalf("CSV data row missing rule A ID: %s", lines[1])
	}
}

func TestConflictReportToHTML_Output(t *testing.T) {
	report := &ConflictReport{
		Conflicts: []Conflict{
			{
				Type:        ConflictTypeCycle,
				RuleAID:     "rule-H1",
				RuleBID:     "rule-H2",
				Severity:    SeverityHigh,
				Description: "cycle detected in rule H1 and H2",
			},
			{
				Type:        ConflictTypeInclusion,
				RuleAID:     "rule-M1",
				RuleBID:     "rule-M2",
				Severity:    SeverityMedium,
				Description: "rule M1 is a strict subset of rule M2",
			},
			{
				Type:        ConflictTypeRedundancy,
				RuleAID:     "rule-L1",
				RuleBID:     "rule-L2",
				Severity:    SeverityLow,
				Description: "identical node sets",
			},
		},
		Summary:           "3 conflicts found",
		AffectedRules:     []string{"rule-H1", "rule-H2", "rule-M1", "rule-M2", "rule-L1", "rule-L2"},
		TotalCheckedPairs: 15,
	}

	data, err := ConflictReportToHTML(report)
	if err != nil {
		t.Fatalf("ConflictReportToHTML failed: %v", err)
	}

	html := string(data)

	// Verify HTML structure
	if !strings.Contains(html, "<!DOCTYPE html>") {
		t.Fatal("missing DOCTYPE declaration")
	}
	if !strings.Contains(html, "<html") {
		t.Fatal("missing html tag")
	}
	if !strings.Contains(html, "医保规则冲突报告") {
		t.Fatal("missing Chinese title")
	}

	// Verify conflict count in summary
	if !strings.Contains(html, "3") {
		t.Fatal("missing conflict count in summary")
	}

	// Verify severity color coding
	if !strings.Contains(html, "#dc2626") && !strings.Contains(html, "#f59e0b") && !strings.Contains(html, "#22c55e") {
		t.Fatal("missing severity color codes")
	}

	// Verify conflict type sections
	if !strings.Contains(html, "环冲突") {
		t.Fatal("missing cycle conflict section")
	}
	if !strings.Contains(html, "包含关系冲突") {
		t.Fatal("missing inclusion conflict section")
	}
	if !strings.Contains(html, "冗余规则冲突") {
		t.Fatal("missing redundancy conflict section")
	}

	// Verify clickable detail toggle
	if !strings.Contains(html, "toggleDetail") {
		t.Fatal("missing JavaScript toggle function")
	}

	// Verify suggestion text appears in detail rows
	if !strings.Contains(html, "建议") {
		t.Fatal("missing resolution suggestion text")
	}
}

func TestConflictReportToHTML_EmptyReport(t *testing.T) {
	report := NewConflictReport()
	data, err := ConflictReportToHTML(report)
	if err != nil {
		t.Fatalf("ConflictReportToHTML failed for empty report: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("empty report HTML should not be empty")
	}
	html := string(data)
	if !strings.Contains(html, "<table>") {
		t.Fatal("empty report should still produce HTML table structure")
	}
}

func TestExportReport_JSON(t *testing.T) {
	report := &ConflictReport{
		Conflicts:       []Conflict{{Type: ConflictTypeCycle, RuleAID: "A", RuleBID: "B", Severity: SeverityHigh, Description: "test"}},
		Summary:         "test summary",
		AffectedRules:   []string{"A", "B"},
		TotalCheckedPairs: 1,
	}
	data, contentType, err := ExportReport(report, "json")
	if err != nil {
		t.Fatalf("ExportReport(json) failed: %v", err)
	}
	if contentType != "application/json" {
		t.Fatalf("expected application/json, got %s", contentType)
	}
	if len(data) == 0 {
		t.Fatal("JSON data should not be empty")
	}
}

func TestExportReport_HTML(t *testing.T) {
	report := &ConflictReport{
		Conflicts:       []Conflict{{Type: ConflictTypeCycle, RuleAID: "A", RuleBID: "B", Severity: SeverityHigh, Description: "test"}},
		Summary:         "test summary",
		AffectedRules:   []string{"A", "B"},
		TotalCheckedPairs: 1,
	}
	data, contentType, err := ExportReport(report, "html")
	if err != nil {
		t.Fatalf("ExportReport(html) failed: %v", err)
	}
	if contentType != "text/html" {
		t.Fatalf("expected text/html, got %s", contentType)
	}
	if len(data) == 0 {
		t.Fatal("HTML data should not be empty")
	}
}

func TestExportReport_CSV(t *testing.T) {
	report := &ConflictReport{
		Conflicts:       []Conflict{{Type: ConflictTypeCycle, RuleAID: "A", RuleBID: "B", Severity: SeverityHigh, Description: "test"}},
		Summary:         "test summary",
		AffectedRules:   []string{"A", "B"},
		TotalCheckedPairs: 1,
	}
	data, contentType, err := ExportReport(report, "csv")
	if err != nil {
		t.Fatalf("ExportReport(csv) failed: %v", err)
	}
	if contentType != "text/csv" {
		t.Fatalf("expected text/csv, got %s", contentType)
	}
	if len(data) == 0 {
		t.Fatal("CSV data should not be empty")
	}
}

func TestExportReport_UnsupportedFormat(t *testing.T) {
	report := NewConflictReport()
	_, _, err := ExportReport(report, "xml")
	if err == nil {
		t.Fatal("expected error for unsupported format 'xml'")
	}
	if !strings.Contains(err.Error(), "unsupported format") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestConflictDetail_Structure(t *testing.T) {
	detail := ConflictDetail{
		ConflictNodes: []string{"node-A", "node-B"},
		RulePath:      []string{"rule-1", "rule-2"},
		Suggestion:    "建议删除重复边",
	}
	if len(detail.ConflictNodes) != 2 {
		t.Fatalf("expected 2 conflict nodes, got %d", len(detail.ConflictNodes))
	}
	if detail.Suggestion == "" {
		t.Fatal("suggestion should not be empty")
	}
}

func TestGenerateResolutionSuggestions_AllTypes(t *testing.T) {
	cases := []struct {
		conflictType ConflictType
		expectEmpty  bool
	}{
		{ConflictTypeCycle, false},
		{ConflictTypeInclusion, false},
		{ConflictTypeRedundancy, false},
		{ConflictTypeOverlap, false},
	}

	for _, tc := range cases {
		c := &Conflict{Type: tc.conflictType}
		suggestion := GenerateResolutionSuggestions(c)
		if suggestion == "" && !tc.expectEmpty {
			t.Errorf("GenerateResolutionSuggestions(%s) returned empty string", tc.conflictType)
		}
	}
}
