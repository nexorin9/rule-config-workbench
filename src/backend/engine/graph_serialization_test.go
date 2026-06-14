package engine

import (
	"testing"
)

func TestSerializeToJSON(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug rule", Conditions: map[string]interface{}{"code": "J01"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diagnosis rule", Conditions: map[string]interface{}{"code": "A01"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	data, err := g.SerializeToJSON()
	if err != nil {
		t.Fatalf("SerializeToJSON failed: %v", err)
	}
	if data == "" {
		t.Fatal("SerializeToJSON returned empty string")
	}
}

func TestDeserializeFromJSON(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug rule", Conditions: map[string]interface{}{"code": "J01"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diagnosis rule", Conditions: map[string]interface{}{"code": "A01"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	data, _ := g.SerializeToJSON()
	g2, err := DeserializeFromJSON(data)
	if err != nil {
		t.Fatalf("DeserializeFromJSON failed: %v", err)
	}
	if g2.NodeCount() != g.NodeCount() {
		t.Errorf("node count mismatch: got %d, want %d", g2.NodeCount(), g.NodeCount())
	}
	if g2.EdgeCount() != g.EdgeCount() {
		t.Errorf("edge count mismatch: got %d, want %d", g2.EdgeCount(), g.EdgeCount())
	}
	n, _ := g2.GetNodeByID("n1")
	if n == nil || n.Label != "drug rule" {
		t.Errorf("node n1 mismatch: got %v", n)
	}
}

func TestSerializeToYAML(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug rule", Conditions: map[string]interface{}{"code": "J01"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n1", RelationType: EdgeTypeConflicts})

	data, err := g.SerializeToYAML()
	if err != nil {
		t.Fatalf("SerializeToYAML failed: %v", err)
	}
	if data == "" {
		t.Fatal("SerializeToYAML returned empty string")
	}
}

func TestDeserializeFromYAML(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug rule", Conditions: map[string]interface{}{"code": "J01"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n1", RelationType: EdgeTypeConflicts})

	data, _ := g.SerializeToYAML()
	g2, err := DeserializeFromYAML(data)
	if err != nil {
		t.Fatalf("DeserializeFromYAML failed: %v", err)
	}
	if g2.NodeCount() != g.NodeCount() {
		t.Errorf("node count mismatch: got %d, want %d", g2.NodeCount(), g.NodeCount())
	}
}

func TestJSONRoundTrip(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeAgeCondition, Label: "age limit", Conditions: map[string]interface{}{"min_age": 18}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeCombination, Label: "combo rule", Conditions: map[string]interface{}{"operator": "and"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeImplies})

	data, _ := g.SerializeToJSON()
	g2, err := DeserializeFromJSON(data)
	if err != nil {
		t.Fatalf("round trip failed: %v", err)
	}
	if g2.NodeCount() != 2 || g2.EdgeCount() != 1 {
		t.Errorf("round trip counts wrong: nodes=%d edges=%d", g2.NodeCount(), g2.EdgeCount())
	}
}

func TestMergeGraphs(t *testing.T) {
	gA := NewGraph()
	gA.AddNode(&Node{ID: "a1", Type: NodeTypeDrugCondition, Label: "A rule"})
	gA.AddEdge(&Edge{ID: "ae1", SourceID: "a1", TargetID: "a1", RelationType: EdgeTypeConflicts})

	gB := NewGraph()
	gB.AddNode(&Node{ID: "a1", Type: NodeTypeDrugCondition, Label: "B rule"}) // same ID as gA node
	gB.AddEdge(&Edge{ID: "be1", SourceID: "a1", TargetID: "a1", RelationType: EdgeTypeConflicts})

	merged, err := MergeGraphs(gA, gB, "b_")
	if err != nil {
		t.Fatalf("MergeGraphs failed: %v", err)
	}
	if merged.NodeCount() != 2 {
		t.Errorf("expected 2 nodes after merge, got %d", merged.NodeCount())
	}
	if merged.EdgeCount() != 2 {
		t.Errorf("expected 2 edges after merge, got %d", merged.EdgeCount())
	}
	if _, err := merged.GetNodeByID("a1"); err != nil {
		t.Errorf("original node a1 should exist: %v", err)
	}
	if _, err := merged.GetNodeByID("b_a1"); err != nil {
		t.Errorf("renamed node b_a1 should exist: %v", err)
	}
}

func TestMergeGraphsPreservesPrefix(t *testing.T) {
	gA := NewGraph()
	gA.AddNode(&Node{ID: "root", Type: NodeTypeDrugCondition, Label: "A"})

	gB := NewGraph()
	gB.AddNode(&Node{ID: "leaf", Type: NodeTypeDiagnosisCondition, Label: "B"})
	gB.AddEdge(&Edge{ID: "edge1", SourceID: "leaf", TargetID: "leaf", RelationType: EdgeTypeDependsOn})

	merged, err := MergeGraphs(gA, gB, "b_")
	if err != nil {
		t.Fatalf("MergeGraphs failed: %v", err)
	}
	// Check that b_'s edge was re-targeted to prefixed IDs
	edges := merged.GetAllEdges()
	for _, e := range edges {
		if e.SourceID == "b_leaf" && e.TargetID == "b_leaf" {
			return // found correct prefixed edge
		}
	}
	t.Errorf("expected edge with b_leaf endpoints, got %v", edges)
}

func TestExtractSubgraph(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "rule1:n1", Type: NodeTypeDrugCondition, Label: "n1"})
	g.AddNode(&Node{ID: "rule1:n2", Type: NodeTypeDiagnosisCondition, Label: "n2"})
	g.AddNode(&Node{ID: "rule2:n3", Type: NodeTypeAgeCondition, Label: "n3"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "rule1:n1", TargetID: "rule1:n2", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "rule1:n1", TargetID: "rule2:n3", RelationType: EdgeTypeDependsOn})

	sub, err := g.ExtractSubgraph("rule1")
	if err != nil {
		t.Fatalf("ExtractSubgraph failed: %v", err)
	}
	if sub.NodeCount() != 2 {
		t.Errorf("expected 2 nodes in rule1 subgraph, got %d", sub.NodeCount())
	}
	if sub.EdgeCount() != 1 {
		t.Errorf("expected 1 edge in rule1 subgraph (cross-rule edge excluded), got %d", sub.EdgeCount())
	}
}

func TestValidateGraphIntegrity(t *testing.T) {
	// Valid graph
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "rule"})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "rule2"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	if err := g.ValidateGraphIntegrity(); err != nil {
		t.Errorf("valid graph should pass integrity check: %v", err)
	}

	// Dangling edge (edge references a non-existent node)
	g3 := NewGraph()
	g3.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "r1"})
	// Manually insert a dangling edge by bypassing AddEdge check
	g3.edges["e1"] = &Edge{ID: "e1", SourceID: "n1", TargetID: "nonexistent", RelationType: EdgeTypeRequires}
	if err := g3.ValidateGraphIntegrity(); err == nil {
		t.Errorf("expected error for dangling edge")
	}
}

func TestValidateGraphIntegrityEmpty(t *testing.T) {
	g := NewGraph()
	if err := g.ValidateGraphIntegrity(); err != nil {
		t.Errorf("empty graph should be valid: %v", err)
	}
}

func TestYAMLConsistency(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"code": "J01"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n1", RelationType: EdgeTypeConflicts})

	yamlData, _ := g.SerializeToYAML()
	g2, err := DeserializeFromYAML(yamlData)
	if err != nil {
		t.Fatalf("YAML round trip failed: %v", err)
	}
	if g2.NodeCount() != g.NodeCount() || g2.EdgeCount() != g.EdgeCount() {
		t.Errorf("YAML round trip counts wrong: got nodes=%d edges=%d, want nodes=%d edges=%d",
			g2.NodeCount(), g2.EdgeCount(), g.NodeCount(), g.EdgeCount())
	}
}