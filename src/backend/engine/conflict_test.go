package engine

import (
	"fmt"
	"testing"
	"time"
)

func node(id string, t NodeType) *Node {
	return &Node{ID: id, Type: t, Label: id}
}

func graphWithNodes(nodeIDs ...string) *Graph {
	g := NewGraph()
	for _, id := range nodeIDs {
		g.AddNode(node(id, NodeTypeDrugCondition))
	}
	return g
}

// ─── NodeSet tests ───────────────────────────────────────────────────────────

func TestNodeSet_Add(t *testing.T) {
	ns := NodeSet{}
	ns.Add("a")
	if !ns.Contains("a") {
		t.Errorf("expected ns to contain 'a'")
	}
	if ns.Contains("b") {
		t.Errorf("expected ns to NOT contain 'b'")
	}
}

func TestNodeSet_IsSubsetOf(t *testing.T) {
	a := NodeSet{"a": true, "b": true}
	b := NodeSet{"a": true, "b": true, "c": true}
	if !a.IsSubsetOf(b) {
		t.Errorf("expected {a,b} ⊆ {a,b,c}")
	}
	if b.IsSubsetOf(a) {
		t.Errorf("expected {a,b,c} ⊄ {a,b}")
	}
}

func TestNodeSet_IsStrictSubsetOf(t *testing.T) {
	a := NodeSet{"a": true, "b": true}
	b := NodeSet{"a": true, "b": true, "c": true}
	if !a.IsStrictSubsetOf(b) {
		t.Errorf("expected {a,b} ⊂ {a,b,c}")
	}
	// Equal sets should NOT be strict subsets
	c := NodeSet{"a": true, "b": true}
	if a.IsStrictSubsetOf(c) {
		t.Errorf("expected equal sets to NOT be strict subset")
	}
}

func TestNodeSet_Equals(t *testing.T) {
	a := NodeSet{"a": true, "b": true}
	b := NodeSet{"a": true, "b": true}
	c := NodeSet{"a": true, "b": true, "c": true}
	if !a.Equals(b) {
		t.Errorf("expected equal sets")
	}
	if a.Equals(c) {
		t.Errorf("expected non-equal sets")
	}
}

func TestNodeSet_Intersection(t *testing.T) {
	a := NodeSet{"a": true, "b": true}
	b := NodeSet{"b": true, "c": true}
	result := a.Intersection(b)
	if result.Size() != 1 {
		t.Errorf("expected 1 common element, got %d", result.Size())
	}
	if !result.Contains("b") {
		t.Errorf("expected intersection to contain 'b'")
	}
}

func TestNodeSet_Difference(t *testing.T) {
	a := NodeSet{"a": true, "b": true}
	b := NodeSet{"b": true, "c": true}
	diff := a.Difference(b)
	if !diff.Contains("a") {
		t.Errorf("expected difference to contain 'a'")
	}
	if diff.Contains("b") {
		t.Errorf("expected difference to NOT contain 'b'")
	}
}

func TestNodeSet_ToSlice(t *testing.T) {
	ns := NodeSet{"c": true, "a": true, "b": true}
	slice := ns.ToSlice()
	if len(slice) != 3 {
		t.Errorf("expected 3 elements, got %d", len(slice))
	}
	// Should be sorted
	for i := 1; i < len(slice); i++ {
		if slice[i-1] > slice[i] {
			t.Errorf("expected sorted slice, got %v", slice)
		}
	}
}

func TestGraphToNodeSet(t *testing.T) {
	g := NewGraph()
	g.AddNode(node("n1", NodeTypeDrugCondition))
	g.AddNode(node("n2", NodeTypeDiagnosisCondition))
	ns := GraphToNodeSet(g)
	if ns.Size() != 2 {
		t.Errorf("expected 2 nodes, got %d", ns.Size())
	}
	if !ns.Contains("n1") || !ns.Contains("n2") {
		t.Errorf("expected ns to contain n1 and n2")
	}
}

// ─── CheckInclusionConflict tests ─────────────────────────────────────────────

func TestCheckInclusionConflict_StrictSubset(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("a", "b", "c")
	if !CheckInclusionConflict(gA, gB) {
		t.Errorf("expected A ⊂ B to be true")
	}
}

func TestCheckInclusionConflict_EqualSets(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("a", "b")
	if CheckInclusionConflict(gA, gB) {
		t.Errorf("equal sets should NOT be strict inclusion")
	}
}

func TestCheckInclusionConflict_Superset(t *testing.T) {
	gA := graphWithNodes("a", "b", "c")
	gB := graphWithNodes("a", "b")
	if CheckInclusionConflict(gA, gB) {
		t.Errorf("A ⊃ B should NOT satisfy A ⊂ B")
	}
}

func TestCheckInclusionConflict_NoOverlap(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("c", "d")
	if CheckInclusionConflict(gA, gB) {
		t.Errorf("non-overlapping sets should NOT be inclusion")
	}
}

func TestCheckInclusionConflict_EmptyA(t *testing.T) {
	gA := graphWithNodes()
	gB := graphWithNodes("a")
	// empty ⊂ non-empty is true by IsStrictSubsetOf: size 0 < size 1 && subset
	if !CheckInclusionConflict(gA, gB) {
		t.Errorf("empty set should be strict subset of non-empty set")
	}
}

func TestCheckInclusionConflict_EmptyB(t *testing.T) {
	gA := graphWithNodes("a")
	gB := graphWithNodes()
	if CheckInclusionConflict(gA, gB) {
		t.Errorf("non-empty ⊂ empty should be false")
	}
}

// ─── CheckEqualSets tests ─────────────────────────────────────────────────────

func TestCheckEqualSets_Equal(t *testing.T) {
	gA := graphWithNodes("a", "b", "c")
	gB := graphWithNodes("c", "a", "b")
	if !CheckEqualSets(gA, gB) {
		t.Errorf("expected identical node sets to be equal")
	}
}

func TestCheckEqualSets_DifferentSizes(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("a", "b", "c")
	if CheckEqualSets(gA, gB) {
		t.Errorf("different sized sets should NOT be equal")
	}
}

func TestCheckEqualSets_PartialOverlap(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("b", "c")
	if CheckEqualSets(gA, gB) {
		t.Errorf("partial overlap should NOT be equal")
	}
}

func TestCheckEqualSets_EmptyBoth(t *testing.T) {
	gA := graphWithNodes()
	gB := graphWithNodes()
	if !CheckEqualSets(gA, gB) {
		t.Errorf("two empty sets should be equal")
	}
}

// ─── CheckPartialOverlap tests ─────────────────────────────────────────────────

func TestCheckPartialOverlap_HasOverlap(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("b", "c")
	if !CheckPartialOverlap(gA, gB) {
		t.Errorf("expected partial overlap when {a,b} ∩ {b,c} = {b}")
	}
}

func TestCheckPartialOverlap_Subset(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("a", "b", "c")
	if CheckPartialOverlap(gA, gB) {
		t.Errorf("strict subset should NOT be partial overlap")
	}
}

func TestCheckPartialOverlap_Equal(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("a", "b")
	if CheckPartialOverlap(gA, gB) {
		t.Errorf("equal sets should NOT be partial overlap")
	}
}

func TestCheckPartialOverlap_NoOverlap(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("c", "d")
	if CheckPartialOverlap(gA, gB) {
		t.Errorf("no overlap should NOT be partial overlap")
	}
}

func TestCheckPartialOverlap_EmptySets(t *testing.T) {
	gA := graphWithNodes()
	gB := graphWithNodes()
	if CheckPartialOverlap(gA, gB) {
		t.Errorf("empty vs empty should NOT be partial overlap")
	}
}

// ─── GetInclusionPath tests ────────────────────────────────────────────────────

func TestGetInclusionPath(t *testing.T) {
	gA := NewGraph()
	gA.AddNode(node("a", NodeTypeDrugCondition))
	gA.AddNode(node("b", NodeTypeDrugCondition))

	gB := NewGraph()
	gB.AddNode(node("a", NodeTypeDrugCondition))
	gB.AddNode(node("b", NodeTypeDrugCondition))
	gB.AddNode(node("c", NodeTypeDiagnosisCondition))

	path := GetInclusionPath("ruleA", "ruleB", gA, gB)

	if path.RuleAID != "ruleA" || path.RuleBID != "ruleB" {
		t.Errorf("expected rule IDs to match")
	}
	if len(path.CommonNodes) != 2 {
		t.Errorf("expected 2 common nodes, got %d", len(path.CommonNodes))
	}
	if len(path.ExclusiveToA) != 0 {
		t.Errorf("expected 0 exclusive to A, got %d", len(path.ExclusiveToA))
	}
	if len(path.ExclusiveToB) != 1 || path.ExclusiveToB[0] != "c" {
		t.Errorf("expected exclusive to B to be [c], got %v", path.ExclusiveToB)
	}
}

func TestGetInclusionPath_NoOverlap(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("c", "d")
	path := GetInclusionPath("ra", "rb", gA, gB)
	if len(path.CommonNodes) != 0 {
		t.Errorf("expected 0 common nodes, got %d", len(path.CommonNodes))
	}
	if len(path.ExclusiveToA) != 2 || len(path.ExclusiveToB) != 2 {
		t.Errorf("expected all exclusive, got A=%d B=%d", len(path.ExclusiveToA), len(path.ExclusiveToB))
	}
}

// ─── DetectCyclesOnly tests ─────────────────────────────────────────────────────

func TestDetectCyclesOnly_NoCycles(t *testing.T) {
	graphs := map[string]*Graph{
		"rule1": graphWithNodes("a", "b"),
		"rule2": graphWithNodes("c", "d"),
	}
	report := DetectCyclesOnly(graphs)
	if len(report.Conflicts) != 0 {
		t.Errorf("expected no cycle conflicts, got %d", len(report.Conflicts))
	}
}

func TestDetectCyclesOnly_WithCycles(t *testing.T) {
	// Create a graph with a self-cycle: n1 -> n2 -> n1
	g1 := NewGraph()
	g1.AddNode(node("n1", NodeTypeDrugCondition))
	g1.AddNode(node("n2", NodeTypeDiagnosisCondition))
	g1.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	g1.AddEdge(&Edge{ID: "e2", SourceID: "n2", TargetID: "n1", RelationType: EdgeTypeRequires})

	graphs := map[string]*Graph{"rule1": g1}
	report := DetectCyclesOnly(graphs)
	if len(report.Conflicts) == 0 {
		t.Errorf("expected at least one cycle conflict")
	}
	if report.Conflicts[0].Type != ConflictTypeCycle {
		t.Errorf("expected cycle conflict type, got %s", report.Conflicts[0].Type)
	}
}

// ─── DetectInclusionOnly tests ─────────────────────────────────────────────────

func TestDetectInclusionOnly_NoInclusion(t *testing.T) {
	graphs := map[string]*Graph{
		"rule1": graphWithNodes("a", "b"),
		"rule2": graphWithNodes("c", "d"),
	}
	report := DetectInclusionOnly(graphs)
	if len(report.Conflicts) != 0 {
		t.Errorf("expected no inclusion conflicts, got %d", len(report.Conflicts))
	}
}

func TestDetectInclusionOnly_WithInclusion(t *testing.T) {
	gA := graphWithNodes("a", "b")
	gB := graphWithNodes("a", "b", "c")
	graphs := map[string]*Graph{"ruleA": gA, "ruleB": gB}
	report := DetectInclusionOnly(graphs)
	if len(report.Conflicts) != 1 {
		t.Errorf("expected 1 inclusion conflict, got %d", len(report.Conflicts))
	}
	if report.Conflicts[0].Type != ConflictTypeInclusion {
		t.Errorf("expected inclusion conflict type")
	}
}

// ─── DetectRedundancyOnly tests ────────────────────────────────────────────────

func TestDetectRedundancyOnly_NoRedundancy(t *testing.T) {
	graphs := map[string]*Graph{
		"rule1": graphWithNodes("a", "b"),
		"rule2": graphWithNodes("c", "d"),
	}
	report := DetectRedundancyOnly(graphs)
	if len(report.Conflicts) != 0 {
		t.Errorf("expected no redundancy conflicts, got %d", len(report.Conflicts))
	}
}

func TestDetectRedundancyOnly_WithRedundancy(t *testing.T) {
	gA := graphWithNodes("a", "b", "c")
	gB := graphWithNodes("c", "a", "b")
	graphs := map[string]*Graph{"rule1": gA, "rule2": gB}
	report := DetectRedundancyOnly(graphs)
	if len(report.Conflicts) != 1 {
		t.Errorf("expected 1 redundancy conflict, got %d", len(report.Conflicts))
	}
	if report.Conflicts[0].Type != ConflictTypeRedundancy {
		t.Errorf("expected redundancy conflict type")
	}
}

// ─── FilterBySeverity tests ────────────────────────────────────────────────────

func TestFilterBySeverity_High(t *testing.T) {
	report := NewConflictReport()
	report.Conflicts = []Conflict{
		{Type: ConflictTypeCycle, Severity: SeverityHigh},
		{Type: ConflictTypeInclusion, Severity: SeverityMedium},
		{Type: ConflictTypeRedundancy, Severity: SeverityLow},
	}
	report.TotalCheckedPairs = 3

	filtered := report.FilterBySeverity(SeverityHigh)
	if len(filtered.Conflicts) != 1 {
		t.Errorf("expected 1 high severity conflict, got %d", len(filtered.Conflicts))
	}
	if filtered.Conflicts[0].Severity != SeverityHigh {
		t.Errorf("expected high severity")
	}
}

func TestFilterBySeverity_Medium(t *testing.T) {
	report := NewConflictReport()
	report.Conflicts = []Conflict{
		{Type: ConflictTypeCycle, Severity: SeverityHigh},
		{Type: ConflictTypeInclusion, Severity: SeverityMedium},
		{Type: ConflictTypeOverlap, Severity: SeverityMedium},
	}
	report.TotalCheckedPairs = 3

	filtered := report.FilterBySeverity(SeverityMedium)
	if len(filtered.Conflicts) != 2 {
		t.Errorf("expected 2 medium severity conflicts, got %d", len(filtered.Conflicts))
	}
}

func TestFilterBySeverity_NoMatch(t *testing.T) {
	report := NewConflictReport()
	report.Conflicts = []Conflict{
		{Type: ConflictTypeCycle, Severity: SeverityHigh},
	}
	report.TotalCheckedPairs = 1

	filtered := report.FilterBySeverity(SeverityLow)
	if len(filtered.Conflicts) != 0 {
		t.Errorf("expected 0 low severity conflicts, got %d", len(filtered.Conflicts))
	}
}

// ─── Performance tests (100+ rules) ───────────────────────────────────────────

func generateLargeRuleSet(n int) map[string]*Graph {
	graphs := make(map[string]*Graph, n)
	for i := 0; i < n; i++ {
		g := NewGraph()
		// Each rule has 3-5 nodes with some overlap to generate conflicts
		nodeCount := 3 + (i % 3)
		for j := 0; j < nodeCount; j++ {
			nodeID := fmt.Sprintf("rule%d_node%d", i, j)
			g.AddNode(node(nodeID, NodeTypeDrugCondition))
		}
		graphs[fmt.Sprintf("rule_%d", i)] = g
	}
	// Add some conflicting pairs
	for i := 0; i < n/10 && i+1 < n; i++ {
		gA := graphs[fmt.Sprintf("rule_%d", i)]
		gB := graphs[fmt.Sprintf("rule_%d", i+1)]
		// Make gA a subset of gB to create inclusion conflict
		for _, n := range gA.GetAllNodes() {
			gB.AddNode(n)
		}
	}
	return graphs
}

func TestDetectAllConflicts_Performance_100Rules(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance test in short mode")
	}
	graphs := generateLargeRuleSet(100)
	start := time.Now()
	report := DetectAllConflicts(graphs)
	elapsed := time.Since(start)
	if elapsed > 5*time.Second {
		t.Errorf("DetectAllConflicts with 100 rules took too long: %v (limit 5s)", elapsed)
	}
	// Should have detected inclusion conflicts
	if len(report.Conflicts) == 0 {
		t.Errorf("expected some conflicts to be detected")
	}
	// Should have checked the right number of pairs: n*(n-1)/2 = 100*99/2 = 4950
	if report.TotalCheckedPairs != 4950 {
		t.Errorf("expected 4950 pairs checked, got %d", report.TotalCheckedPairs)
	}
}

func TestDetectAllConflicts_Performance_500Rules(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance test in short mode")
	}
	graphs := generateLargeRuleSet(500)
	start := time.Now()
	report := DetectAllConflicts(graphs)
	elapsed := time.Since(start)
	// 500 rules = 500*499/2 = 124750 pairs - should still complete reasonably
	if elapsed > 30*time.Second {
		t.Errorf("DetectAllConflicts with 500 rules took too long: %v (limit 30s)", elapsed)
	}
	if report.TotalCheckedPairs != 124750 {
		t.Errorf("expected 124750 pairs checked, got %d", report.TotalCheckedPairs)
	}
	t.Logf("DetectAllConflicts with 500 rules completed in %v", elapsed)
}