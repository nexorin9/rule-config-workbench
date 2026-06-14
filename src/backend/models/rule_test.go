package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNodeSerialization(t *testing.T) {
	node := Node{
		ID:    "node-001",
		Type:  NodeTypeDrugCondition,
		Label: "药品适应症限制",
		Conditions: []Condition{
			{Field: "drug_code", Operator: "==", Value: "J01AA01"},
		},
		Position: &Position{X: 100.0, Y: 200.0},
	}

	data, err := SerializeRule(&Rule{ID: "r1", Name: "test", Nodes: []Node{node}, Edges: []Edge{}})
	if err != nil {
		t.Fatalf("SerializeRule failed: %v", err)
	}

	rule, err := DeserializeRule(data)
	if err != nil {
		t.Fatalf("DeserializeRule failed: %v", err)
	}

	if len(rule.Nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(rule.Nodes))
	}
	if rule.Nodes[0].ID != "node-001" {
		t.Errorf("expected node ID 'node-001', got '%s'", rule.Nodes[0].ID)
	}
	if rule.Nodes[0].Type != NodeTypeDrugCondition {
		t.Errorf("expected node type 'drug_condition', got '%s'", rule.Nodes[0].Type)
	}
}

func TestNodeSetOperations(t *testing.T) {
	a := NodeSet{"n1": true, "n2": true}
	b := NodeSet{"n2": true, "n3": true}

	// IsSubsetOf
	if !a.IsSubsetOf(a) {
		t.Error("set should be subset of itself")
	}
	if a.IsSubsetOf(b) {
		t.Error("a should not be subset of b")
	}

	// IsStrictSubsetOf
	if a.IsStrictSubsetOf(a) {
		t.Error("strict subset should be false for same set")
	}

	// Union
	u := a.Union(b)
	if u.Size() != 3 {
		t.Errorf("union size expected 3, got %d", u.Size())
	}

	// Intersection
	i := a.Intersection(b)
	if i.Size() != 1 {
		t.Errorf("intersection size expected 1, got %d", i.Size())
	}

	// Difference
	d := a.Difference(b)
	if d.Size() != 1 {
		t.Errorf("difference size expected 1, got %d", d.Size())
	}

	// Equals
	a2 := NodeSet{"n1": true, "n2": true}
	if !a.Equals(a2) {
		t.Error("identical sets should be equal")
	}

	// ToSlice
	slice := a.ToSlice()
	if len(slice) != 2 {
		t.Errorf("ToSlice length expected 2, got %d", len(slice))
	}
}

func TestRuleJSONRoundTrip(t *testing.T) {
	rule := &Rule{
		ID:      "rule-001",
		Name:    "抗生素使用规则",
		Version: "1.0.0",
		Nodes: []Node{
			{
				ID:    "n1",
				Type:  NodeTypeDrugCondition,
				Label: "青霉素限制",
				Conditions: []Condition{
					{Field: "drug_code", Operator: "==", Value: "J01CA01"},
				},
				Position: &Position{X: 10.0, Y: 20.0},
			},
			{
				ID:    "n2",
				Type:  NodeTypeDiagnosisCondition,
				Label: "皮试要求",
				Conditions: []Condition{
					{Field: "diagnosis_code", Operator: "in", Value: []string{"Z01.201", "Z01.202"}},
				},
			},
		},
		Edges: []Edge{
			{ID: "e1", SourceID: "n2", TargetID: "n1", RelationType: RelationTypeRequires},
		},
		CreatedAt: time.Date(2026, 6, 14, 8, 0, 0, 0, time.UTC),
		CreatedBy: "admin",
	}

	data, err := json.Marshal(rule)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var restored Rule
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if restored.ID != rule.ID {
		t.Errorf("ID mismatch: expected %s, got %s", rule.ID, restored.ID)
	}
	if len(restored.Nodes) != 2 {
		t.Errorf("Nodes count mismatch: expected 2, got %d", len(restored.Nodes))
	}
	if len(restored.Edges) != 1 {
		t.Errorf("Edges count mismatch: expected 1, got %d", len(restored.Edges))
	}
	if restored.Edges[0].RelationType != RelationTypeRequires {
		t.Errorf("Edge RelationType mismatch: expected 'requires', got '%s'", restored.Edges[0].RelationType)
	}
}

func TestVersionModel(t *testing.T) {
	version := Version{
		ID:           "v-001",
		RuleID:       "rule-001",
		VersionNum:   1,
		Changelog:    "initial version",
		CreatedBy:    "admin",
		CreatedAt:    time.Date(2026, 6, 14, 8, 0, 0, 0, time.UTC),
	}

	data, err := json.Marshal(version)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var restored Version
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if restored.VersionNum != 1 {
		t.Errorf("VersionNum mismatch: expected 1, got %d", restored.VersionNum)
	}
}

func TestAuditLogModel(t *testing.T) {
	log := AuditLog{
		ID:        "log-001",
		Action:    AuditActionCreate,
		Operator:  "admin",
		Timestamp: time.Date(2026, 6, 14, 8, 0, 0, 0, time.UTC),
		Details:   map[string]string{"rule_id": "rule-001"},
		RuleID:    "rule-001",
	}

	data, err := json.Marshal(log)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var restored AuditLog
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if restored.Action != AuditActionCreate {
		t.Errorf("Action mismatch: expected 'create', got '%s'", restored.Action)
	}
}

func TestNodeListToSet(t *testing.T) {
	nodes := []Node{
		{ID: "n1"},
		{ID: "n2"},
		{ID: "n3"},
	}

	s := NodeListToSet(nodes)
	if s.Size() != 3 {
		t.Errorf("expected size 3, got %d", s.Size())
	}
	if !s.Contains("n1") || !s.Contains("n2") || !s.Contains("n3") {
		t.Error("set should contain all three node IDs")
	}
	if s.Contains("n4") {
		t.Error("set should not contain n4")
	}
}

func TestConditionInNode(t *testing.T) {
	node := Node{
		ID:    "n1",
		Type:  NodeTypeDrugCondition,
		Label: "test drug",
		Conditions: []Condition{
			{Field: "age", Operator: ">=", Value: 18},
			{Field: "gender", Operator: "==", Value: "M"},
		},
	}

	data, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var restored Node
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if len(restored.Conditions) != 2 {
		t.Errorf("expected 2 conditions, got %d", len(restored.Conditions))
	}
}