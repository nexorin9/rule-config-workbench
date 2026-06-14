package engine

import (
	"testing"
)

func nodeFromArgs(id string, nt NodeType, label string, conditions map[string]interface{}) *Node {
	return &Node{ID: id, Type: nt, Label: label, Conditions: conditions}
}

func edgeFromArgs(id, src, dst string, rt EdgeType) *Edge {
	return &Edge{ID: id, SourceID: src, TargetID: dst, RelationType: rt}
}

func TestNewTransitiveClosure_EmptyGraph(t *testing.T) {
	g := NewGraph()
	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error for empty graph, got %v", err)
	}
	if tc.NodeCount() != 0 {
		t.Fatalf("expected 0 nodes, got %d", tc.NodeCount())
	}
}

func TestNewTransitiveClosure_SingleNode(t *testing.T) {
	g := NewGraph()
	g.AddNode(nodeFromArgs("n1", NodeTypeDrugCondition, "drug A", nil))

	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tc.NodeCount() != 1 {
		t.Fatalf("expected 1 node, got %d", tc.NodeCount())
	}

	// No edges, so n1 cannot reach itself (transitive closure excludes self-reachability by convention).
	reachable, err := tc.CanReach("n1", "n1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reachable {
		t.Fatalf("n1 should not reach itself in transitive closure (no self-loops by default)")
	}
}

func TestNewTransitiveClosure_LinearChain(t *testing.T) {
	// A -> B -> C
	g := NewGraph()
	g.AddNode(nodeFromArgs("A", NodeTypeDrugCondition, "drug A", nil))
	g.AddNode(nodeFromArgs("B", NodeTypeDiagnosisCondition, "diag B", nil))
	g.AddNode(nodeFromArgs("C", NodeTypeAgeCondition, "age C", nil))
	g.AddEdge(edgeFromArgs("e1", "A", "B", EdgeTypeRequires))
	g.AddEdge(edgeFromArgs("e2", "B", "C", EdgeTypeRequires))

	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tc.NodeCount() != 3 {
		t.Fatalf("expected 3 nodes, got %d", tc.NodeCount())
	}

	// A can reach B and C.
	if reachable, _ := tc.CanReach("A", "B"); !reachable {
		t.Error("expected A to reach B")
	}
	if reachable, _ := tc.CanReach("A", "C"); !reachable {
		t.Error("expected A to reach C")
	}
	// B can reach C.
	if reachable, _ := tc.CanReach("B", "C"); !reachable {
		t.Error("expected B to reach C")
	}
	// C cannot reach A or B.
	if reachable, _ := tc.CanReach("C", "A"); reachable {
		t.Error("expected C not to reach A")
	}
	if reachable, _ := tc.CanReach("C", "B"); reachable {
		t.Error("expected C not to reach B")
	}
}

func TestNewTransitiveClosure_Diamond(t *testing.T) {
	//   A
	//  / \
	// B   C
	//  \ /
	//   D
	g := NewGraph()
	g.AddNode(nodeFromArgs("A", NodeTypeDrugCondition, "drug A", nil))
	g.AddNode(nodeFromArgs("B", NodeTypeDiagnosisCondition, "diag B", nil))
	g.AddNode(nodeFromArgs("C", NodeTypeAgeCondition, "age C", nil))
	g.AddNode(nodeFromArgs("D", NodeTypeGenderCondition, "gender D", nil))
	g.AddEdge(edgeFromArgs("e1", "A", "B", EdgeTypeRequires))
	g.AddEdge(edgeFromArgs("e2", "A", "C", EdgeTypeRequires))
	g.AddEdge(edgeFromArgs("e3", "B", "D", EdgeTypeRequires))
	g.AddEdge(edgeFromArgs("e4", "C", "D", EdgeTypeRequires))

	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// A can reach D via both paths.
	if reachable, _ := tc.CanReach("A", "D"); !reachable {
		t.Error("expected A to reach D")
	}
	// B can reach D.
	if reachable, _ := tc.CanReach("B", "D"); !reachable {
		t.Error("expected B to reach D")
	}
	// D cannot reach A or B.
	if reachable, _ := tc.CanReach("D", "A"); reachable {
		t.Error("expected D not to reach A")
	}
}

func TestNewTransitiveClosure_Cycle(t *testing.T) {
	// A -> B -> C -> A (cycle)
	g := NewGraph()
	g.AddNode(nodeFromArgs("A", NodeTypeDrugCondition, "drug A", nil))
	g.AddNode(nodeFromArgs("B", NodeTypeDiagnosisCondition, "diag B", nil))
	g.AddNode(nodeFromArgs("C", NodeTypeAgeCondition, "age C", nil))
	g.AddEdge(edgeFromArgs("e1", "A", "B", EdgeTypeRequires))
	g.AddEdge(edgeFromArgs("e2", "B", "C", EdgeTypeRequires))
	g.AddEdge(edgeFromArgs("e3", "C", "A", EdgeTypeRequires))

	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// In a cycle, every node can reach every other node.
	tests := [][2]string{{"A", "B"}, {"B", "C"}, {"C", "A"}, {"A", "C"}, {"B", "A"}, {"C", "B"}}
	for _, pair := range tests {
		if reachable, _ := tc.CanReach(pair[0], pair[1]); !reachable {
			t.Errorf("expected %s to reach %s in cyclic graph", pair[0], pair[1])
		}
	}
}

func TestTransitiveClosure_GetReachableNodes(t *testing.T) {
	g := NewGraph()
	g.AddNode(nodeFromArgs("A", NodeTypeDrugCondition, "drug A", nil))
	g.AddNode(nodeFromArgs("B", NodeTypeDiagnosisCondition, "diag B", nil))
	g.AddNode(nodeFromArgs("C", NodeTypeAgeCondition, "age C", nil))
	g.AddEdge(edgeFromArgs("e1", "A", "B", EdgeTypeRequires))
	g.AddEdge(edgeFromArgs("e2", "B", "C", EdgeTypeRequires))

	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	reachable, err := tc.GetReachableNodes("A")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(reachable) != 2 {
		t.Fatalf("expected 2 reachable nodes from A, got %d: %v", len(reachable), reachable)
	}
}

func TestTransitiveClosure_GetAncestors(t *testing.T) {
	g := NewGraph()
	g.AddNode(nodeFromArgs("A", NodeTypeDrugCondition, "drug A", nil))
	g.AddNode(nodeFromArgs("B", NodeTypeDiagnosisCondition, "diag B", nil))
	g.AddNode(nodeFromArgs("C", NodeTypeAgeCondition, "age C", nil))
	g.AddEdge(edgeFromArgs("e1", "A", "B", EdgeTypeRequires))
	g.AddEdge(edgeFromArgs("e2", "B", "C", EdgeTypeRequires))

	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	ancestors, err := tc.GetAncestors("C")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ancestors) != 2 {
		t.Fatalf("expected 2 ancestors for C, got %d: %v", len(ancestors), ancestors)
	}
}

func TestTransitiveClosure_IncrementalUpdate_NewEdge(t *testing.T) {
	// Start with A -> B.
	g := NewGraph()
	g.AddNode(nodeFromArgs("A", NodeTypeDrugCondition, "drug A", nil))
	g.AddNode(nodeFromArgs("B", NodeTypeDiagnosisCondition, "diag B", nil))
	g.AddEdge(edgeFromArgs("e1", "A", "B", EdgeTypeRequires))

	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if reachable, _ := tc.CanReach("A", "B"); !reachable {
		t.Error("expected A to reach B before adding new edge")
	}
	if reachable, _ := tc.CanReach("A", "C"); reachable {
		t.Error("expected A not to reach C before adding new edge")
	}

	// Add B -> C edge.
	g.AddNode(nodeFromArgs("C", NodeTypeAgeCondition, "age C", nil))
	g.AddEdge(edgeFromArgs("e2", "B", "C", EdgeTypeRequires))
	err = tc.IncrementalUpdate(g, edgeFromArgs("e2", "B", "C", EdgeTypeRequires))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Now A should reach C via B.
	if reachable, _ := tc.CanReach("A", "C"); !reachable {
		t.Error("expected A to reach C after incremental update")
	}
}

func TestTransitiveClosure_UnknownNode(t *testing.T) {
	g := NewGraph()
	g.AddNode(nodeFromArgs("A", NodeTypeDrugCondition, "drug A", nil))

	tc, err := NewTransitiveClosure(g)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = tc.CanReach("A", "unknown")
	if err == nil {
		t.Error("expected error for unknown target node")
	}

	_, err = tc.CanReach("unknown", "A")
	if err == nil {
		t.Error("expected error for unknown source node")
	}
}

func TestTransitiveClosure_NilGraph(t *testing.T) {
	_, err := NewTransitiveClosure(nil)
	if err == nil {
		t.Error("expected error for nil graph")
	}
}