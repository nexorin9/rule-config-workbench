package engine

import (
	"encoding/json"
	"testing"
)

func TestValidator_ValidateNodeIDs(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "node1", Type: NodeTypeDrugCondition, Label: "Drug A"})
	g.AddNode(&Node{ID: "node2", Type: NodeTypeDiagnosisCondition, Label: "Diagnosis A"})
	g.AddEdge(&Edge{ID: "edge1", SourceID: "node1", TargetID: "node2", RelationType: EdgeTypeRequires})

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateNodeIDs(report)

	if len(report.Issues) != 0 {
		t.Errorf("Expected no issues for unique IDs, got %d", len(report.Issues))
	}
}

func TestValidator_ValidateEdgeReferences(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "node1", Type: NodeTypeDrugCondition, Label: "Drug A"})
	g.AddNode(&Node{ID: "node2", Type: NodeTypeDiagnosisCondition, Label: "Diagnosis A"})
	g.AddEdge(&Edge{ID: "edge1", SourceID: "node1", TargetID: "node2", RelationType: EdgeTypeRequires})

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateEdgeReferences(report)

	if len(report.Issues) != 0 {
		t.Errorf("Expected no issues for valid edge references, got %d", len(report.Issues))
	}
}

func TestValidator_ValidateEdgeReferences_DanglingEdge(t *testing.T) {
	// Create graph with dangling edge via JSON unmarshal (bypasses AddEdge validation)
	jsonData := `{
		"nodes": [{"id": "node1", "type": "drug_condition", "label": "Drug A"}],
		"edges": [{"id": "edge1", "source_id": "node1", "target_id": "node2", "relation_type": "requires"}]
	}`
	g := NewGraph()
	json.Unmarshal([]byte(jsonData), g)

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateEdgeReferences(report)

	found := false
	for _, issue := range report.Issues {
		if issue.IssueType == "dangling_reference" && issue.NodeID == "node2" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected dangling reference issue for non-existent target node")
	}
}

func TestValidator_ValidateRuleCompleteness(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "node1", Type: NodeTypeDrugCondition, Label: "Drug A"})
	g.AddNode(&Node{ID: "node2", Type: NodeTypeDiagnosisCondition, Label: "Diagnosis A"})
	g.AddEdge(&Edge{ID: "edge1", SourceID: "node1", TargetID: "node2", RelationType: EdgeTypeRequires})

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateRuleCompleteness(report)

	if len(report.Issues) != 0 {
		t.Errorf("Expected no issues for valid rule, got %d", len(report.Issues))
	}
}

func TestValidator_ValidateRuleCompleteness_EmptyRule(t *testing.T) {
	g := NewGraph()
	// Empty graph - no nodes

	rule := &Rule{
		ID:      "rule1",
		Name:    "Empty Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateRuleCompleteness(report)

	found := false
	for _, issue := range report.Issues {
		if issue.IssueType == "missing_node" && issue.RuleID == "rule1" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected missing_node issue for empty rule")
	}
}

func TestValidator_ValidateConditionSyntax(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{
		ID:    "node1",
		Type:  NodeTypeDrugCondition,
		Label: "Drug A",
		Conditions: map[string]interface{}{
			"field":    "age",
			"operator": ">",
			"value":    18,
		},
	})

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateConditionSyntax(report)

	if len(report.Issues) != 0 {
		t.Errorf("Expected no issues for valid condition, got %d", len(report.Issues))
	}
}

func TestValidator_ValidateNoCyclesBeforeImport_NoCycles(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "node1", Type: NodeTypeDrugCondition, Label: "Drug A"})
	g.AddNode(&Node{ID: "node2", Type: NodeTypeDiagnosisCondition, Label: "Diagnosis A"})
	g.AddEdge(&Edge{ID: "edge1", SourceID: "node1", TargetID: "node2", RelationType: EdgeTypeRequires})

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateNoCyclesBeforeImport(report)

	if len(report.Issues) != 0 {
		t.Errorf("Expected no issues for acyclic graph, got %d", len(report.Issues))
	}
}

func TestValidator_ValidateNoCyclesBeforeImport_WithSelfLoop(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "node1", Type: NodeTypeDrugCondition, Label: "Drug A"})
	g.AddEdge(&Edge{ID: "edge1", SourceID: "node1", TargetID: "node1", RelationType: EdgeTypeRequires})

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateNoCyclesBeforeImport(report)

	found := false
	for _, issue := range report.Issues {
		if issue.IssueType == "cycle" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected cycle issue for self-loop")
	}
}

func TestValidator_ValidateDuplicateRules_NoDuplicates(t *testing.T) {
	g1 := NewGraph()
	g1.AddNode(&Node{ID: "node1", Type: NodeTypeDrugCondition, Label: "Drug A"})
	rule1 := &Rule{ID: "rule1", Name: "Rule A", Graph: g1, Version: 1}

	g2 := NewGraph()
	g2.AddNode(&Node{ID: "node2", Type: NodeTypeDrugCondition, Label: "Drug B"})
	rule2 := &Rule{ID: "rule2", Name: "Rule B", Graph: g2, Version: 1}

	v := NewValidator([]*Rule{rule1, rule2})
	report := &ValidationReport{}
	v.ValidateDuplicateRules(report)

	if len(report.Issues) != 0 {
		t.Errorf("Expected no issues for unique rules, got %d", len(report.Issues))
	}
}

func TestValidator_ValidateDuplicateRules_WithDuplicates(t *testing.T) {
	g1 := NewGraph()
	g1.AddNode(&Node{ID: "node1", Type: NodeTypeDrugCondition, Label: "Drug A"})
	rule1 := &Rule{ID: "rule1", Name: "Rule A", Graph: g1, Version: 1}

	g2 := NewGraph()
	g2.AddNode(&Node{ID: "node2", Type: NodeTypeDrugCondition, Label: "Drug A"})
	rule2 := &Rule{ID: "rule2", Name: "Rule A", Graph: g2, Version: 1}

	v := NewValidator([]*Rule{rule1, rule2})
	report := &ValidationReport{}
	v.ValidateDuplicateRules(report)

	found := false
	for _, issue := range report.Issues {
		if issue.IssueType == "duplicate_rule" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected duplicate_rule issue for duplicate rules")
	}
}

func TestValidator_ValidateAll(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "node1", Type: NodeTypeDrugCondition, Label: "Drug A"})
	g.AddNode(&Node{ID: "node2", Type: NodeTypeDiagnosisCondition, Label: "Diagnosis A"})
	g.AddEdge(&Edge{ID: "edge1", SourceID: "node1", TargetID: "node2", RelationType: EdgeTypeRequires})

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := v.ValidateAll()

	if !report.Valid {
		t.Errorf("Expected valid report for correct rule, got invalid with %d issues", len(report.Issues))
	}
}

func TestValidator_GenerateValidationReport(t *testing.T) {
	v := NewValidator([]*Rule{})
	report := &ValidationReport{
		Valid:  true,
		Issues: []ValidationIssue{},
	}

	output := v.GenerateValidationReport(report)
	if output == "" {
		t.Error("Expected non-empty report output")
	}
}

func TestValidator_GenerateValidationReport_WithIssues(t *testing.T) {
	v := NewValidator([]*Rule{})
	report := &ValidationReport{
		Valid:  false,
		Issues: []ValidationIssue{
			{Severity: "error", RuleID: "rule1", IssueType: "cycle", Message: "Cycle detected"},
		},
		ErrorCount: 1,
	}

	output := v.GenerateValidationReport(report)
	if output == "" {
		t.Error("Expected non-empty report output")
	}
}

func TestValidator_ValidateRuleCompleteness_OrphanNode(t *testing.T) {
	// Create graph with one connected node and one orphan node via JSON
	jsonData := `{
		"nodes": [
			{"id": "node1", "type": "drug_condition", "label": "Drug A"},
			{"id": "node2", "type": "drug_condition", "label": "Drug B"}
		],
		"edges": [{"id": "edge1", "source_id": "node1", "target_id": "node1", "relation_type": "requires"}]
	}`
	g := NewGraph()
	json.Unmarshal([]byte(jsonData), g)

	rule := &Rule{
		ID:      "rule1",
		Name:    "Test Rule",
		Graph:   g,
		Version: 1,
	}

	v := NewValidator([]*Rule{rule})
	report := &ValidationReport{}
	v.ValidateRuleCompleteness(report)

	found := false
	for _, issue := range report.Issues {
		// node2 is not connected by any edge - it's an orphan
		if issue.IssueType == "missing_node" && issue.NodeID == "node2" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected orphan node warning for disconnected node2")
	}
}