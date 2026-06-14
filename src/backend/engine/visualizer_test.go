package engine

import (
	"encoding/json"
	"testing"
)

func TestExportForDagEditor(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "药品规则1"})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "诊断规则1"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	data, err := ExportForDagEditor(g)
	if err != nil {
		t.Fatalf("ExportForDagEditor failed: %v", err)
	}
	if len(data.Nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(data.Nodes))
	}
	if len(data.Edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(data.Edges))
	}
	if data.Metadata.LayoutMethod != "force_directed" {
		t.Errorf("expected layout_method force_directed, got %s", data.Metadata.LayoutMethod)
	}
	if data.Metadata.NodeCount != 2 {
		t.Errorf("expected node_count 2, got %d", data.Metadata.NodeCount)
	}
}

func TestExportForDagEditor_EmptyGraph(t *testing.T) {
	g := NewGraph()
	data, err := ExportForDagEditor(g)
	if err != nil {
		t.Fatalf("ExportForDagEditor empty graph failed: %v", err)
	}
	if len(data.Nodes) != 0 {
		t.Fatalf("expected 0 nodes for empty graph, got %d", len(data.Nodes))
	}
}

func TestExportForDagEditor_NilGraph(t *testing.T) {
	_, err := ExportForDagEditor(nil)
	if err == nil {
		t.Fatal("expected error for nil graph")
	}
}

func TestGenerateNodePositions(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "规则1"})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "规则2"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeConflicts})

	data, err := GenerateNodePositions(g)
	if err != nil {
		t.Fatalf("GenerateNodePositions failed: %v", err)
	}
	if len(data.Nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(data.Nodes))
	}
	for _, n := range data.Nodes {
		if n.X < 0 || n.X > 4000 {
			t.Errorf("node %s x out of range: %f", n.ID, n.X)
		}
		if n.Y < 0 || n.Y > 4000 {
			t.Errorf("node %s y out of range: %f", n.ID, n.Y)
		}
		if n.Style.BackgroundColor == "" {
			t.Errorf("node %s missing background color", n.ID)
		}
	}
}

func TestComputeEdgeStyle(t *testing.T) {
	tests := []struct {
		edgeType   EdgeType
		wantStroke string
		wantDash  string
	}{
		{EdgeTypeRequires, "#1976D2", ""},
		{EdgeTypeConflicts, "#D32F2F", "5,3"},
		{EdgeTypeImplies, "#388E3C", "2,4"},
		{EdgeTypeDependsOn, "#F57C00", "8,4"},
	}

	for _, tc := range tests {
		e := &Edge{ID: "test", SourceID: "a", TargetID: "b", RelationType: tc.edgeType}
		style := ComputeEdgeStyle(e)
		if style.Stroke != tc.wantStroke {
			t.Errorf("edge type %s: expected stroke %s, got %s", tc.edgeType, tc.wantStroke, style.Stroke)
		}
		if style.StrokeDash != tc.wantDash {
			t.Errorf("edge type %s: expected dash %s, got %s", tc.edgeType, tc.wantDash, style.StrokeDash)
		}
		if tc.edgeType == EdgeTypeConflicts && !style.Animated {
			t.Errorf("EdgeTypeConflicts should be animated")
		}
	}
}

func TestGenerateMinimapData(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "规则1"})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "规则2"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	vdata, err := ExportForDagEditor(g)
	if err != nil {
		t.Fatalf("ExportForDagEditor failed: %v", err)
	}

	mm := GenerateMinimapData(vdata, 800, 600)
	if mm == nil {
		t.Fatal("GenerateMinimapData returned nil")
	}
	if len(mm.Nodes) != 2 {
		t.Fatalf("expected 2 minimap nodes, got %d", len(mm.Nodes))
	}
	if mm.ViewportW != 800 || mm.ViewportH != 600 {
		t.Errorf("viewport dimensions mismatch: got %.2f x %.2f", mm.ViewportW, mm.ViewportH)
	}
	if mm.Scale <= 0 {
		t.Errorf("minimap scale should be positive, got %f", mm.Scale)
	}
	for _, mn := range mm.Nodes {
		if mn.X < 0 || mn.Y < 0 {
			t.Errorf("minimap node %s out of range: (%.2f, %.2f)", mn.ID, mn.X, mn.Y)
		}
	}
}

func TestGenerateMinimapData_NilInput(t *testing.T) {
	mm := GenerateMinimapData(nil, 800, 600)
	if mm != nil {
		t.Errorf("expected nil for nil input, got %+v", mm)
	}
}

func TestExportConflictHighlightData(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "rule_a", Type: NodeTypeDrugCondition, Label: "规则A"})
	g.AddNode(&Node{ID: "rule_b", Type: NodeTypeDiagnosisCondition, Label: "规则B"})
	g.AddEdge(&Edge{ID: "conflict_edge", SourceID: "rule_a", TargetID: "rule_b", RelationType: EdgeTypeConflicts})

	conflicts := []*Conflict{
		{Type: ConflictTypeCycle, RuleAID: "rule_a", RuleBID: "rule_b"},
	}

	hd := ExportConflictHighlightData(g, conflicts)
	if hd.TotalConflicts != 1 {
		t.Errorf("expected TotalConflicts=1, got %d", hd.TotalConflicts)
	}
	if len(hd.HighlightedNodes) != 2 {
		t.Errorf("expected 2 highlighted nodes, got %d", len(hd.HighlightedNodes))
	}
}

func TestExportConflictHighlightData_NilInput(t *testing.T) {
	hd := ExportConflictHighlightData(nil, nil)
	if hd == nil {
		t.Fatal("expected non-nil result for nil input")
	}
	if hd.TotalConflicts != 0 {
		t.Errorf("expected 0 conflicts for nil input, got %d", hd.TotalConflicts)
	}
}

func TestVisualizerJSONRoundTrip(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "药品X"})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeAgeCondition, Label: "年龄限制"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	data, err := ExportForDagEditor(g)
	if err != nil {
		t.Fatalf("ExportForDagEditor failed: %v", err)
	}

	// Serialize to JSON and back
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var restored GraphVisualizationData
	if err := json.Unmarshal(jsonBytes, &restored); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if len(restored.Nodes) != len(data.Nodes) {
		t.Errorf("node count mismatch after round-trip: got %d, want %d", len(restored.Nodes), len(data.Nodes))
	}
	if len(restored.Edges) != len(data.Edges) {
		t.Errorf("edge count mismatch after round-trip: got %d, want %d", len(restored.Edges), len(data.Edges))
	}
	if restored.Metadata.LayoutMethod != data.Metadata.LayoutMethod {
		t.Errorf("layout method mismatch: got %s, want %s", restored.Metadata.LayoutMethod, data.Metadata.LayoutMethod)
	}
}

func BenchmarkVisualizerExport(b *testing.B) {
	g := NewGraph()
	for i := 0; i < 1000; i++ {
		g.AddNode(&Node{
			ID:    visNodeID(i),
			Type:  NodeTypeDrugCondition,
			Label: "规则",
		})
	}
	for i := 0; i < 999; i++ {
		g.AddEdge(&Edge{
			ID:           visEdgeID(i),
			SourceID:     visNodeID(i),
			TargetID:     visNodeID(i + 1),
			RelationType: EdgeTypeRequires,
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ExportForDagEditor(g)
		if err != nil {
			b.Fatalf("ExportForDagEditor failed: %v", err)
		}
	}
}

func visNodeID(i int) string  { return "n" + visItoa(i) }
func visEdgeID(i int) string  { return "e" + visItoa(i) }
func visItoa(i int) string {
	if i == 0 {
		return "0"
	}
	res := ""
	for i > 0 {
		res = string(rune('0'+i%10)) + res
		i /= 10
	}
	return res
}