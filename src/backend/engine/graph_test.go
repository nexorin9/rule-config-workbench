package engine

import (
	"fmt"
	"testing"
)

func TestNewGraph(t *testing.T) {
	g := NewGraph()
	if g == nil {
		t.Fatal("NewGraph returned nil")
	}
	if g.NodeCount() != 0 {
		t.Errorf("expected empty graph, got %d nodes", g.NodeCount())
	}
	if g.EdgeCount() != 0 {
		t.Errorf("expected empty graph, got %d edges", g.EdgeCount())
	}
}

func TestAddNode(t *testing.T) {
	g := NewGraph()
	node := &Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"code": "D001"}}

	err := g.AddNode(node)
	if err != nil {
		t.Fatalf("AddNode failed: %v", err)
	}
	if g.NodeCount() != 1 {
		t.Errorf("expected 1 node, got %d", g.NodeCount())
	}

	// duplicate node
	err = g.AddNode(node)
	if err == nil {
		t.Error("expected error on duplicate node, got nil")
	}

	// empty id
	err = g.AddNode(&Node{ID: "", Type: NodeTypeDrugCondition})
	if err == nil {
		t.Error("expected error on empty id, got nil")
	}
}

func TestRemoveNode(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A"}
	n2 := &Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag X"}
	g.AddNode(n1)
	g.AddNode(n2)
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	err := g.RemoveNode("n1")
	if err != nil {
		t.Fatalf("RemoveNode failed: %v", err)
	}
	if g.NodeCount() != 1 {
		t.Errorf("expected 1 node after remove, got %d", g.NodeCount())
	}
	if g.EdgeCount() != 0 {
		t.Errorf("expected 0 edges after node remove, got %d", g.EdgeCount())
	}

	// remove non-existent
	err = g.RemoveNode("n999")
	if err == nil {
		t.Error("expected error on remove non-existent node, got nil")
	}
}

func TestUpdateNode(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "old label"}
	g.AddNode(n1)

	newLabel := "new label"
	newConditions := map[string]interface{}{"code": "D002"}
	err := g.UpdateNode("n1", newLabel, newConditions)
	if err != nil {
		t.Fatalf("UpdateNode failed: %v", err)
	}

	node, _ := g.GetNodeByID("n1")
	if node.Label != newLabel {
		t.Errorf("expected label %q, got %q", newLabel, node.Label)
	}
	if node.Conditions["code"] != "D002" {
		t.Errorf("expected condition code D002, got %v", node.Conditions["code"])
	}

	// update non-existent
	err = g.UpdateNode("n999", "label", nil)
	if err == nil {
		t.Error("expected error on update non-existent node, got nil")
	}
}

func TestAddEdge(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition}
	n2 := &Node{ID: "n2", Type: NodeTypeDiagnosisCondition}
	g.AddNode(n1)
	g.AddNode(n2)

	edge := &Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires}
	err := g.AddEdge(edge)
	if err != nil {
		t.Fatalf("AddEdge failed: %v", err)
	}
	if g.EdgeCount() != 1 {
		t.Errorf("expected 1 edge, got %d", g.EdgeCount())
	}

	// duplicate edge
	err = g.AddEdge(edge)
	if err == nil {
		t.Error("expected error on duplicate edge, got nil")
	}

	// empty id
	err = g.AddEdge(&Edge{ID: "", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	if err == nil {
		t.Error("expected error on empty edge id, got nil")
	}

	// source not found
	err = g.AddEdge(&Edge{ID: "e2", SourceID: "n999", TargetID: "n2", RelationType: EdgeTypeRequires})
	if err == nil {
		t.Error("expected error on source not found, got nil")
	}

	// target not found
	err = g.AddEdge(&Edge{ID: "e3", SourceID: "n1", TargetID: "n999", RelationType: EdgeTypeRequires})
	if err == nil {
		t.Error("expected error on target not found, got nil")
	}
}

func TestRemoveEdge(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition}
	n2 := &Node{ID: "n2", Type: NodeTypeDiagnosisCondition}
	g.AddNode(n1)
	g.AddNode(n2)
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	err := g.RemoveEdge("e1")
	if err != nil {
		t.Fatalf("RemoveEdge failed: %v", err)
	}
	if g.EdgeCount() != 0 {
		t.Errorf("expected 0 edges, got %d", g.EdgeCount())
	}

	// remove non-existent
	err = g.RemoveEdge("e999")
	if err == nil {
		t.Error("expected error on remove non-existent edge, got nil")
	}
}

func TestGetNodeByID(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A"}
	g.AddNode(n1)

	node, err := g.GetNodeByID("n1")
	if err != nil {
		t.Fatalf("GetNodeByID failed: %v", err)
	}
	if node.ID != "n1" {
		t.Errorf("expected node id n1, got %s", node.ID)
	}

	_, err = g.GetNodeByID("n999")
	if err == nil {
		t.Error("expected error on get non-existent node, got nil")
	}
}

func TestGetEdgeByID(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition}
	n2 := &Node{ID: "n2", Type: NodeTypeDiagnosisCondition}
	g.AddNode(n1)
	g.AddNode(n2)
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	edge, err := g.GetEdgeByID("e1")
	if err != nil {
		t.Fatalf("GetEdgeByID failed: %v", err)
	}
	if edge.ID != "e1" {
		t.Errorf("expected edge id e1, got %s", edge.ID)
	}

	_, err = g.GetEdgeByID("e999")
	if err == nil {
		t.Error("expected error on get non-existent edge, got nil")
	}
}

func TestGetNeighbors(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition}
	n2 := &Node{ID: "n2", Type: NodeTypeDiagnosisCondition}
	n3 := &Node{ID: "n3", Type: NodeTypeAgeCondition}
	g.AddNode(n1)
	g.AddNode(n2)
	g.AddNode(n3)
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "n1", TargetID: "n3", RelationType: EdgeTypeConflicts})

	neighbors := g.GetNeighbors("n1")
	if len(neighbors) != 2 {
		t.Errorf("expected 2 neighbors, got %d", len(neighbors))
	}

	// node with no edges
	neighbors = g.GetNeighbors("n2")
	if len(neighbors) != 0 {
		t.Errorf("expected 0 neighbors for n2, got %d", len(neighbors))
	}
}

func TestGetAllNodes(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition})

	nodes := g.GetAllNodes()
	if len(nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(nodes))
	}
}

func TestGetAllEdges(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition}
	n2 := &Node{ID: "n2", Type: NodeTypeDiagnosisCondition}
	g.AddNode(n1)
	g.AddNode(n2)
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	edges := g.GetAllEdges()
	if len(edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(edges))
	}
}

func TestIsolatedNode(t *testing.T) {
	g := NewGraph()
	// add node with no edges
	g.AddNode(&Node{ID: "isolated", Type: NodeTypeDrugCondition})
	if g.NodeCount() != 1 {
		t.Errorf("expected 1 node, got %d", g.NodeCount())
	}
	if g.EdgeCount() != 0 {
		t.Errorf("expected 0 edges, got %d", g.EdgeCount())
	}

	node, err := g.GetNodeByID("isolated")
	if err != nil {
		t.Fatalf("GetNodeByID failed: %v", err)
	}
	if node.ID != "isolated" {
		t.Errorf("expected node id isolated, got %s", node.ID)
	}
}

func TestMultipleEdgesBetweenSameNodes(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition}
	n2 := &Node{ID: "n2", Type: NodeTypeDiagnosisCondition}
	g.AddNode(n1)
	g.AddNode(n2)

	// two different edge types between same node pair
	err := g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	if err != nil {
		t.Fatalf("AddEdge e1 failed: %v", err)
	}
	err = g.AddEdge(&Edge{ID: "e2", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeConflicts})
	if err != nil {
		t.Fatalf("AddEdge e2 failed: %v", err)
	}

	if g.EdgeCount() != 2 {
		t.Errorf("expected 2 edges, got %d", g.EdgeCount())
	}

	neighbors := g.GetNeighbors("n1")
	if len(neighbors) != 2 {
		t.Errorf("expected 2 neighbors, got %d", len(neighbors))
	}
}

// --- Cycle Detection Tests (Task 9) ---

func TestDetectSelfLoop(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition}
	g.AddNode(n1)

	// no self-loop
	if edgeID := g.DetectSelfLoop("n1"); edgeID != "" {
		t.Errorf("expected no self-loop, got %s", edgeID)
	}

	// add self-loop
	g.AddEdge(&Edge{ID: "self1", SourceID: "n1", TargetID: "n1", RelationType: EdgeTypeConflicts})
	if edgeID := g.DetectSelfLoop("n1"); edgeID != "self1" {
		t.Errorf("expected self-loop edge self1, got %s", edgeID)
	}
}

func TestDetectAllCycles_EmptyGraph(t *testing.T) {
	g := NewGraph()
	cycles := g.DetectAllCycles()
	if len(cycles) != 0 {
		t.Errorf("expected 0 cycles in empty graph, got %d", len(cycles))
	}
}

func TestDetectAllCycles_SingleNodeNoEdges(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition})
	cycles := g.DetectAllCycles()
	if len(cycles) != 0 {
		t.Errorf("expected 0 cycles for single isolated node, got %d", len(cycles))
	}
}

func TestDetectAllCycles_SelfLoop(t *testing.T) {
	g := NewGraph()
	n1 := &Node{ID: "n1", Type: NodeTypeDrugCondition}
	g.AddNode(n1)
	g.AddEdge(&Edge{ID: "self", SourceID: "n1", TargetID: "n1", RelationType: EdgeTypeConflicts})

	cycles := g.DetectAllCycles()
	if len(cycles) != 1 {
		t.Fatalf("expected 1 cycle, got %d", len(cycles))
	}
	if len(cycles[0].Nodes) != 2 || cycles[0].Nodes[0] != "n1" || cycles[0].Nodes[1] != "n1" {
		t.Errorf("unexpected self-loop cycle path: %v", cycles[0].Nodes)
	}
}

func TestDetectAllCycles_BinaryCycle(t *testing.T) {
	// A → B → A
	g := NewGraph()
	g.AddNode(&Node{ID: "a", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "b", Type: NodeTypeDiagnosisCondition})
	g.AddEdge(&Edge{ID: "e1", SourceID: "a", TargetID: "b", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "b", TargetID: "a", RelationType: EdgeTypeRequires})

	cycles := g.DetectAllCycles()
	if len(cycles) == 0 {
		t.Fatal("expected at least 1 cycle for a→b→a, got 0")
	}
	// cycle path should contain both a and b
	foundA, foundB := false, false
	for _, nid := range cycles[0].Nodes {
		if nid == "a" {
			foundA = true
		}
		if nid == "b" {
			foundB = true
		}
	}
	if !foundA || !foundB {
		t.Errorf("cycle should contain both a and b, got: %v", cycles[0].Nodes)
	}
}

func TestDetectAllCycles_MultipleCycles(t *testing.T) {
	// Triangle: A→B→C→A
	g := NewGraph()
	g.AddNode(&Node{ID: "a", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "b", Type: NodeTypeDiagnosisCondition})
	g.AddNode(&Node{ID: "c", Type: NodeTypeAgeCondition})
	g.AddEdge(&Edge{ID: "e1", SourceID: "a", TargetID: "b", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "b", TargetID: "c", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e3", SourceID: "c", TargetID: "a", RelationType: EdgeTypeRequires})

	cycles := g.DetectAllCycles()
	if len(cycles) == 0 {
		t.Fatal("expected at least 1 cycle for triangle, got 0")
	}
}

func TestDetectAllCycles_NoCycle(t *testing.T) {
	// Linear: A → B → C (no cycle)
	g := NewGraph()
	g.AddNode(&Node{ID: "a", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "b", Type: NodeTypeDiagnosisCondition})
	g.AddNode(&Node{ID: "c", Type: NodeTypeAgeCondition})
	g.AddEdge(&Edge{ID: "e1", SourceID: "a", TargetID: "b", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "b", TargetID: "c", RelationType: EdgeTypeRequires})

	cycles := g.DetectAllCycles()
	if len(cycles) != 0 {
		t.Errorf("expected 0 cycles for linear chain, got %d", len(cycles))
	}
}

func TestDetectAllCycles_SelfLoopPlusChain(t *testing.T) {
	// n1 self-loop + n1→n2 chain
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition})
	g.AddEdge(&Edge{ID: "self", SourceID: "n1", TargetID: "n1", RelationType: EdgeTypeConflicts})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	cycles := g.DetectAllCycles()
	if len(cycles) != 1 {
		t.Fatalf("expected 1 cycle (self-loop), got %d", len(cycles))
	}
}

func TestDetectCrossRuleCycles_DependsOn(t *testing.T) {
	// Cross-rule: A(depends_on)→B(depends_on)→A forms a cross-rule cycle
	g := NewGraph()
	g.AddNode(&Node{ID: "a", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "b", Type: NodeTypeDiagnosisCondition})
	g.AddEdge(&Edge{ID: "e1", SourceID: "a", TargetID: "b", RelationType: EdgeTypeDependsOn})
	g.AddEdge(&Edge{ID: "e2", SourceID: "b", TargetID: "a", RelationType: EdgeTypeDependsOn})

	cycles := g.DetectCrossRuleCycles()
	if len(cycles) == 0 {
		t.Fatal("expected cross-rule cycle via depends_on edges, got 0")
	}
}

func TestDetectLocalCycles_SingleRule(t *testing.T) {
	// Local triangle within one rule
	g := NewGraph()
	g.AddNode(&Node{ID: "a", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "b", Type: NodeTypeDiagnosisCondition})
	g.AddNode(&Node{ID: "c", Type: NodeTypeAgeCondition})
	g.AddEdge(&Edge{ID: "e1", SourceID: "a", TargetID: "b", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "b", TargetID: "c", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e3", SourceID: "c", TargetID: "a", RelationType: EdgeTypeRequires})

	ruleNodes := map[string]bool{"a": true, "b": true, "c": true}
	cycles := g.DetectLocalCycles("a", ruleNodes)
	if len(cycles) == 0 {
		t.Fatal("expected local cycle within rule, got 0")
	}
}

func TestDetectLocalCycles_SkipsCrossRuleEdges(t *testing.T) {
	// A→B (rule1) and B→A (rule2) — local cycle on rule1 should skip B→A
	g := NewGraph()
	g.AddNode(&Node{ID: "a", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "b", Type: NodeTypeDiagnosisCondition})
	g.AddEdge(&Edge{ID: "e1", SourceID: "a", TargetID: "b", RelationType: EdgeTypeRequires})
	// e2 belongs to different rule, skip it
	g.AddEdge(&Edge{ID: "e2", SourceID: "b", TargetID: "a", RelationType: EdgeTypeRequires})

	ruleNodesA := map[string]bool{"a": true} // only a's rule
	cycles := g.DetectLocalCycles("a", ruleNodesA)
	if len(cycles) != 0 {
		t.Errorf("expected 0 local cycles when cross-rule edge is skipped, got %d", len(cycles))
	}
}

func TestGetCyclePath(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "a", Type: NodeTypeDrugCondition})
	g.AddNode(&Node{ID: "b", Type: NodeTypeDiagnosisCondition})
	g.AddEdge(&Edge{ID: "e1", SourceID: "a", TargetID: "b", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "b", TargetID: "a", RelationType: EdgeTypeRequires})

	cycles := g.DetectAllCycles()
	if len(cycles) == 0 {
		t.Fatal("no cycles found")
	}
	path := g.GetCyclePath(&cycles[0])
	if len(path) == 0 {
		t.Error("GetCyclePath returned empty slice")
	}
}

func Benchmark_CycleDetection(b *testing.B) {
	g := NewGraph()
	// Build a graph with 1000 nodes in a chain plus last→first cycle
	nodeCount := 1000
	for i := 0; i < nodeCount; i++ {
		g.AddNode(&Node{ID: fmt.Sprintf("n%d", i), Type: NodeTypeDrugCondition})
	}
	for i := 0; i < nodeCount-1; i++ {
		g.AddEdge(&Edge{
			ID:           fmt.Sprintf("e%d", i),
			SourceID:     fmt.Sprintf("n%d", i),
			TargetID:     fmt.Sprintf("n%d", i+1),
			RelationType: EdgeTypeRequires,
		})
	}
	// Close the cycle: last → first
	g.AddEdge(&Edge{
		ID:           fmt.Sprintf("e_last"),
		SourceID:     fmt.Sprintf("n%d", nodeCount-1),
		TargetID:     "n0",
		RelationType: EdgeTypeRequires,
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cycles := g.DetectAllCycles()
		if len(cycles) == 0 {
			b.Fatal("expected cycles in benchmark graph")
		}
	}
}