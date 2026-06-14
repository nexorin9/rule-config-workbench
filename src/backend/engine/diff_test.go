package engine

import (
	"testing"
)

func makeTestGraph() *Graph {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "阿司匹林", Conditions: map[string]interface{}{"drug_code": "A01"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "高血压", Conditions: map[string]interface{}{"diag_code": "I10"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	return g
}

func makeV2Graph() *Graph {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "阿司匹林", Conditions: map[string]interface{}{"drug_code": "A01"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "高血压", Conditions: map[string]interface{}{"diag_code": "I10"}})
	g.AddNode(&Node{ID: "n3", Type: NodeTypeAgeCondition, Label: "年龄限制", Conditions: map[string]interface{}{"age_min": 65}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "n1", TargetID: "n3", RelationType: EdgeTypeRequires})
	return g
}

func makeModifiedGraph() *Graph {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "阿司匹林肠溶片", Conditions: map[string]interface{}{"drug_code": "A01", "form": "enteric"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "高血压", Conditions: map[string]interface{}{"diag_code": "I10"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	return g
}

func makeEmptyGraph() *Graph {
	return NewGraph()
}

func TestCompareRules_IdenticalRules(t *testing.T) {
	g := makeTestGraph()
	ruleA := &Rule{ID: "r1", Name: "规则A", Graph: g}
	ruleB := &Rule{ID: "r2", Name: "规则B", Graph: g}

	diff := CompareRules(ruleA, ruleB)

	if diff.HasDifferences() {
		t.Errorf("identical rules should have no differences, got %+v", diff)
	}
	if diff.TotalChanges() != 0 {
		t.Errorf("expected 0 total changes, got %d", diff.TotalChanges())
	}
}

func TestCompareRules_AddedNodes(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeV2Graph()}

	diff := CompareRules(ruleA, ruleB)

	if len(diff.AddedNodes) != 1 {
		t.Errorf("expected 1 added node, got %d", len(diff.AddedNodes))
	}
	if diff.AddedNodes[0].NodeID != "n3" {
		t.Errorf("expected added node n3, got %s", diff.AddedNodes[0].NodeID)
	}
	if len(diff.RemovedNodes) != 0 {
		t.Errorf("expected 0 removed nodes, got %d", len(diff.RemovedNodes))
	}
}

func TestCompareRules_RemovedNodes(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeV2Graph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeTestGraph()}

	diff := CompareRules(ruleA, ruleB)

	if len(diff.RemovedNodes) != 1 {
		t.Errorf("expected 1 removed node, got %d", len(diff.RemovedNodes))
	}
	if diff.RemovedNodes[0].NodeID != "n3" {
		t.Errorf("expected removed node n3, got %s", diff.RemovedNodes[0].NodeID)
	}
}

func TestCompareRules_ModifiedNodes(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeModifiedGraph()}

	diff := CompareRules(ruleA, ruleB)

	if len(diff.ModifiedNodes) < 1 {
		t.Errorf("expected at least 1 modified node, got %d", len(diff.ModifiedNodes))
	}
}

func TestCompareRules_AddedEdges(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeV2Graph()}

	diff := CompareRules(ruleA, ruleB)

	if len(diff.AddedEdges) != 1 {
		t.Errorf("expected 1 added edge, got %d", len(diff.AddedEdges))
	}
	if diff.AddedEdges[0].EdgeID != "e2" {
		t.Errorf("expected added edge e2, got %s", diff.AddedEdges[0].EdgeID)
	}
}

func TestCompareRules_RemovedEdges(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeV2Graph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeTestGraph()}

	diff := CompareRules(ruleA, ruleB)

	if len(diff.RemovedEdges) != 1 {
		t.Errorf("expected 1 removed edge, got %d", len(diff.RemovedEdges))
	}
	if diff.RemovedEdges[0].EdgeID != "e2" {
		t.Errorf("expected removed edge e2, got %s", diff.RemovedEdges[0].EdgeID)
	}
}

func TestCompareRules_NilGraphs(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: nil}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: nil}

	diff := CompareRules(ruleA, ruleB)

	if diff.HasDifferences() {
		t.Errorf("both nil should have no differences")
	}
}

func TestCompareRules_OneNilGraph(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: nil}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeTestGraph()}

	diff := CompareRules(ruleA, ruleB)

	if !diff.HasDifferences() {
		t.Errorf("nil vs non-nil should have differences")
	}
	if len(diff.AddedNodes) != 2 {
		t.Errorf("expected 2 added nodes, got %d", len(diff.AddedNodes))
	}
}

func TestRuleDiff_HasDifferences(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeV2Graph()}

	diff := CompareRules(ruleA, ruleB)

	if !diff.HasDifferences() {
		t.Errorf("v1 vs v2 should have differences")
	}
	if diff.TotalChanges() == 0 {
		t.Errorf("expected non-zero total changes")
	}
}

func TestRuleDiff_GenerateDiffReport(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeV2Graph()}

	diff := CompareRules(ruleA, ruleB)
	report := diff.GenerateDiffReport()

	if report == "" {
		t.Errorf("report should not be empty")
	}
}

func TestRuleDiff_GenerateDiffReport_NoChanges(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeTestGraph()}

	diff := CompareRules(ruleA, ruleB)
	report := diff.GenerateDiffReport()

	if report == "" {
		t.Errorf("report should not be empty for no-change case")
	}
}

func TestApplyDiffToGraph(t *testing.T) {
	base := makeTestGraph()
	ruleA := &Rule{ID: "r1", Name: "A", Graph: base}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeV2Graph()}

	diff := CompareRules(ruleA, ruleB)

	// ApplyDiffToGraph removes nodes/edges marked as removed in diff.
	// With direction "a_to_b", n3 (added in B) is not added to base.
	// This test verifies the removal behavior when direction is "a_to_b".
	result := ApplyDiffToGraph(base, diff, "a_to_b")

	// Base has 2 nodes, no removed nodes in diff, so result should still have 2
	if len(result.nodes) != 2 {
		t.Errorf("expected 2 nodes (additions not applied in a_to_b direction), got %d", len(result.nodes))
	}

	// Test b_to_a direction: removes nodes present in base but not in B
	ruleV2 := &Rule{ID: "r1", Name: "A", Graph: makeV2Graph()}
	ruleTest := &Rule{ID: "r2", Name: "B", Graph: makeTestGraph()}
	diffReverse := CompareRules(ruleV2, ruleTest)
	resultReverse := ApplyDiffToGraph(makeV2Graph(), diffReverse, "b_to_a")

	// In b_to_a, n3 was removed (it's in V2 but not in test), so result should have 2 nodes
	if len(resultReverse.nodes) != 2 {
		t.Errorf("expected 2 nodes after removing n3, got %d", len(resultReverse.nodes))
	}
}

func TestApplyDiffToGraph_NilBase(t *testing.T) {
	diff := &RuleDiff{
		RuleAID: "r1",
		RuleBID: "r2",
		AddedNodes: []NodeDiff{{NodeID: "n1", NodeLabel: "test"}},
	}

	result := ApplyDiffToGraph(nil, diff, "a_to_b")

	if result == nil {
		t.Errorf("should not return nil graph")
	}
}

func TestDetectNodeModifications(t *testing.T) {
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "阿司匹林", Conditions: map[string]interface{}{"code": "A01"}}
	n2 := &Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "阿司匹林", Conditions: map[string]interface{}{"code": "A01"}}
	n3 := &Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "布洛芬", Conditions: map[string]interface{}{"code": "A01"}}

	modifications := detectNodeModifications(n1, n2)
	if len(modifications) != 0 {
		t.Errorf("identical nodes should have no modifications, got %v", modifications)
	}

	modifications = detectNodeModifications(n1, n3)
	if len(modifications) != 1 {
		t.Errorf("expected 1 modification (label), got %d: %v", len(modifications), modifications)
	}
}

func TestConditionsEqual(t *testing.T) {
	c1 := map[string]interface{}{"drug_code": "A01", "form": "tablet"}
	c2 := map[string]interface{}{"drug_code": "A01", "form": "tablet"}
	c3 := map[string]interface{}{"drug_code": "A01", "form": "capsule"}

	if !conditionsEqual(c1, c2) {
		t.Errorf("identical conditions should be equal")
	}
	if conditionsEqual(c1, c3) {
		t.Errorf("different conditions should not be equal")
	}
	if conditionsEqual(c1, map[string]interface{}{}) {
		t.Errorf("different length should not be equal")
	}
}

func TestDetectAddedNodes_Helper(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeV2Graph()}

	diff := CompareRules(ruleA, ruleB)
	added := diff.DetectAddedNodes()

	if len(added) != 1 {
		t.Errorf("expected 1 added node, got %d", len(added))
	}
}

func TestDetectRemovedNodes_Helper(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeV2Graph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeTestGraph()}

	diff := CompareRules(ruleA, ruleB)
	removed := diff.DetectRemovedNodes()

	if len(removed) != 1 {
		t.Errorf("expected 1 removed node, got %d", len(removed))
	}
}

func TestDetectModifiedNodes_Helper(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeModifiedGraph()}

	diff := CompareRules(ruleA, ruleB)
	modified := diff.DetectModifiedNodes()

	if len(modified) < 1 {
		t.Errorf("expected at least 1 modified node, got %d", len(modified))
	}
}

func TestDetectAddedEdges_Helper(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeTestGraph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeV2Graph()}

	diff := CompareRules(ruleA, ruleB)
	added := diff.DetectAddedEdges()

	if len(added) != 1 {
		t.Errorf("expected 1 added edge, got %d", len(added))
	}
}

func TestDetectRemovedEdges_Helper(t *testing.T) {
	ruleA := &Rule{ID: "r1", Name: "A", Graph: makeV2Graph()}
	ruleB := &Rule{ID: "r2", Name: "B", Graph: makeTestGraph()}

	diff := CompareRules(ruleA, ruleB)
	removed := diff.DetectRemovedEdges()

	if len(removed) != 1 {
		t.Errorf("expected 1 removed edge, got %d", len(removed))
	}
}