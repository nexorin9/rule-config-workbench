package engine

import (
	"testing"
)

func TestAnalyzeRuleChange(t *testing.T) {
	graph := NewRuleDependencyGraph()

	// Create test rules
	ruleA := &Rule{ID: "rule-a", Name: "Rule A"}
	ruleB := &Rule{ID: "rule-b", Name: "Rule B"}
	ruleC := &Rule{ID: "rule-c", Name: "Rule C"}
	ruleD := &Rule{ID: "rule-d", Name: "Rule D"}

	graph.AddRule(ruleA)
	graph.AddRule(ruleB)
	graph.AddRule(ruleC)
	graph.AddRule(ruleD)

	// Create dependency chain: A -> B -> C -> D
	graph.AddInterRuleEdge("rule-a", "rule-b", EdgeTypeDependsOn)
	graph.AddInterRuleEdge("rule-b", "rule-c", EdgeTypeDependsOn)
	graph.AddInterRuleEdge("rule-c", "rule-d", EdgeTypeDependsOn)

	// Test impact analysis for rule A
	report, err := AnalyzeRuleChange(graph, "rule-a")
	if err != nil {
		t.Fatalf("AnalyzeRuleChange failed: %v", err)
	}

	if report.Analysis == nil {
		t.Fatal("Analysis should not be nil")
	}

	if report.Analysis.ChangedRuleID != "rule-a" {
		t.Errorf("ChangedRuleID = %s, want rule-a", report.Analysis.ChangedRuleID)
	}

	// Rule A should affect B, C, D (downstream)
	if len(report.Analysis.DependentRules) != 3 {
		t.Errorf("DependentRules count = %d, want 3", len(report.Analysis.DependentRules))
	}

	// Rule A has no prerequisites
	if len(report.Analysis.PrerequisiteRules) != 0 {
		t.Errorf("PrerequisiteRules count = %d, want 0", len(report.Analysis.PrerequisiteRules))
	}
}

func TestGetDependentRules(t *testing.T) {
	graph := NewRuleDependencyGraph()

	// Create diamond dependency: A -> B, A -> C, B -> D, C -> D
	ruleA := &Rule{ID: "rule-a", Name: "Rule A"}
	ruleB := &Rule{ID: "rule-b", Name: "Rule B"}
	ruleC := &Rule{ID: "rule-c", Name: "Rule C"}
	ruleD := &Rule{ID: "rule-d", Name: "Rule D"}

	graph.AddRule(ruleA)
	graph.AddRule(ruleB)
	graph.AddRule(ruleC)
	graph.AddRule(ruleD)

	graph.AddInterRuleEdge("rule-a", "rule-b", EdgeTypeDependsOn)
	graph.AddInterRuleEdge("rule-a", "rule-c", EdgeTypeDependsOn)
	graph.AddInterRuleEdge("rule-b", "rule-d", EdgeTypeDependsOn)
	graph.AddInterRuleEdge("rule-c", "rule-d", EdgeTypeDependsOn)

	// Rule A should affect B, C, D
	dependent := graph.GetDependentRules("rule-a")
	if len(dependent) != 3 {
		t.Errorf("GetDependentRules count = %d, want 3", len(dependent))
	}
}

func TestGetPrerequisiteRules(t *testing.T) {
	graph := NewRuleDependencyGraph()

	ruleA := &Rule{ID: "rule-a", Name: "Rule A"}
	ruleB := &Rule{ID: "rule-b", Name: "Rule B"}
	ruleC := &Rule{ID: "rule-c", Name: "Rule C"}

	graph.AddRule(ruleA)
	graph.AddRule(ruleB)
	graph.AddRule(ruleC)

	// C depends on B, B depends on A
	graph.AddInterRuleEdge("rule-c", "rule-b", EdgeTypeDependsOn)
	graph.AddInterRuleEdge("rule-b", "rule-a", EdgeTypeDependsOn)

	// Rule C should have B and A as prerequisites
	prereq := graph.GetPrerequisiteRules("rule-c")
	if len(prereq) != 2 {
		t.Errorf("GetPrerequisiteRules count = %d, want 2", len(prereq))
	}
}

func TestEstimateImpactScope(t *testing.T) {
	graph := NewRuleDependencyGraph()

	ruleA := &Rule{ID: "rule-a", Name: "Rule A"}
	ruleB := &Rule{ID: "rule-b", Name: "Rule B"}
	ruleC := &Rule{ID: "rule-c", Name: "Rule C"}

	graph.AddRule(ruleA)
	graph.AddRule(ruleB)
	graph.AddRule(ruleC)

	// A -> B -> C
	graph.AddInterRuleEdge("rule-a", "rule-b", EdgeTypeDependsOn)
	graph.AddInterRuleEdge("rule-b", "rule-c", EdgeTypeDependsOn)

	// 2 dependent rules / 3 total rules = 66.67%
	scope := EstimateImpactScope(graph, "rule-a", 100)
	if scope < 50 || scope > 80 {
		t.Errorf("EstimateImpactScope = %.2f, want around 66", scope)
	}
}

func TestSimulateWithHistoricalData(t *testing.T) {
	graph := NewRuleDependencyGraph()

	ruleA := &Rule{ID: "rule-a", Name: "Rule A"}
	ruleB := &Rule{ID: "rule-b", Name: "Rule B"}

	graph.AddRule(ruleA)
	graph.AddRule(ruleB)

	graph.AddInterRuleEdge("rule-a", "rule-b", EdgeTypeDependsOn)

	// Create 10 historical orders
	historicalData := make([]map[string]interface{}, 10)
	for i := 0; i < 10; i++ {
		historicalData[i] = map[string]interface{}{
			"order_id": i,
			"drug_code": "D001",
		}
	}

	result, err := SimulateWithHistoricalData(graph, "rule-a", historicalData)
	if err != nil {
		t.Fatalf("SimulateWithHistoricalData failed: %v", err)
	}

	if result.TotalOrders != 10 {
		t.Errorf("TotalOrders = %d, want 10", result.TotalOrders)
	}

	if result.RuleID != "rule-a" {
		t.Errorf("RuleID = %s, want rule-a", result.RuleID)
	}
}

func TestGenerateImpactReport(t *testing.T) {
	graph := NewRuleDependencyGraph()

	ruleA := &Rule{ID: "rule-a", Name: "Rule A"}
	graph.AddRule(ruleA)

	report, err := AnalyzeRuleChange(graph, "rule-a")
	if err != nil {
		t.Fatalf("AnalyzeRuleChange failed: %v", err)
	}

	output := GenerateImpactReport(report)
	if output == "" {
		t.Error("GenerateImpactReport returned empty string")
	}

	// Should contain key sections
	if !contains(output, "规则变更影响分析报告") {
		t.Error("Report should contain header")
	}
	if !contains(output, "变更规则") {
		t.Error("Report should contain changed rule info")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
