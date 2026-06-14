package engine

import (
	"bytes"
	"testing"
)

// --- Unit tests ---

func TestExportRulePackage_Valid(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag-X"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	rules := []*Rule{{ID: "r1", Name: "DrugDiag", Graph: g, Version: 1}}
	meta := RulePackageMetadata{Name: "test-pkg", Author: "tester"}

	pkg, err := ExportRulePackage(rules, meta, "1.0.0")
	if err != nil {
		t.Fatalf("ExportRulePackage failed: %v", err)
	}
	if pkg.Version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", pkg.Version)
	}
	if len(pkg.Rules) != 1 {
		t.Errorf("expected 1 rule, got %d", len(pkg.Rules))
	}
}

func TestExportRulePackage_EmptyRules(t *testing.T) {
	_, err := ExportRulePackage([]*Rule{}, RulePackageMetadata{}, "1.0.0")
	if err == nil {
		t.Error("expected error for empty rules, got nil")
	}
}

func TestExportRulePackage_NilGraph(t *testing.T) {
	rules := []*Rule{{ID: "r1", Name: "Bad", Graph: nil}}
	_, err := ExportRulePackage(rules, RulePackageMetadata{}, "1.0.0")
	if err == nil {
		t.Error("expected error for nil graph, got nil")
	}
}

func TestRulePackage_RoundTrip(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag-X"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})

	rules := []*Rule{{ID: "r1", Name: "DrugDiag", Graph: g, Version: 1}}
	meta := RulePackageMetadata{Name: "round-trip-test", Author: "tester"}

	pkg, err := ExportRulePackage(rules, meta, "1.0.0")
	if err != nil {
		t.Fatalf("ExportRulePackage failed: %v", err)
	}

	data, err := pkg.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	imported, err := ImportRulePackage(data)
	if err != nil {
		t.Fatalf("ImportRulePackage failed: %v", err)
	}
	if len(imported) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(imported))
	}
	if imported[0].ID != "r1" {
		t.Errorf("expected rule ID r1, got %s", imported[0].ID)
	}
	if len(imported[0].Graph.GetAllNodes()) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(imported[0].Graph.GetAllNodes()))
	}
	if len(imported[0].Graph.GetAllEdges()) != 1 {
		t.Errorf("expected 1 edge, got %d", len(imported[0].Graph.GetAllEdges()))
	}
}

func TestFromJSON_Invalid(t *testing.T) {
	_, err := FromJSON([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

func TestRulePackage_ValidateRulePackage_DuplicateNodeID(t *testing.T) {
	// Construct a valid package, serialize, corrupt the JSON to inject duplicate
	// node IDs, then deserialize — Graph.UnmarshalJSON should reject it.
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag-X"})
	rules := []*Rule{{ID: "r1", Name: "Dup", Graph: g}}
	pkg, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "dup-test"}, "1.0.0")
	validJSON, _ := pkg.ToJSON()
	// Inject a duplicate n1 entry into the nodes array in the JSON.
	corruptJSON := bytes.Replace(validJSON,
		[]byte(`"id": "n1"`),
		[]byte(`"id": "n1"}, {"id": "n1", "type": "diagnosis_condition", "label": "diag-X", "conditions": {}`),
		1)
	_, err := ImportRulePackage(corruptJSON)
	if err == nil {
		t.Error("expected error for duplicate node ID, got nil")
	}
}

func TestRulePackage_ValidateRulePackage_DanglingEdge(t *testing.T) {
	// AddEdge prevents dangling edges at construction time, so manually
	// inject a dangling edge into internal maps to simulate a corrupt package.
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	dangling := &Edge{ID: "e1", SourceID: "n1", TargetID: "n99", RelationType: EdgeTypeRequires}
	g.edges["e1"] = dangling
	g.adj["n1"] = append(g.adj["n1"], dangling)
	rules := []*Rule{{ID: "r1", Name: "Dangle", Graph: g}}
	pkg, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "dangle-test"}, "1.0.0")
	err := pkg.ValidateRulePackage()
	if err == nil {
		t.Error("expected error for dangling edge, got nil")
	}
}

func TestRulePackage_ValidateRulePackage_EmptyRuleID(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	rules := []*Rule{{ID: "", Name: "Bad", Graph: g}}
	pkg, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "empty-id-test"}, "1.0.0")
	err := pkg.ValidateRulePackage()
	if err == nil {
		t.Error("expected error for empty rule ID, got nil")
	}
}

func TestMergeRulePackages(t *testing.T) {
	g1 := NewGraph()
	g1.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	rulesA := []*Rule{{ID: "r1", Name: "RuleA", Graph: g1, Version: 1}}

	g2 := NewGraph()
	g2.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"}) // same ID, should be renumbered
	rulesB := []*Rule{{ID: "r1", Name: "RuleB", Graph: g2, Version: 1}}

	pkgA, _ := ExportRulePackage(rulesA, RulePackageMetadata{Name: "pkgA"}, "1.0.0")
	pkgB, _ := ExportRulePackage(rulesB, RulePackageMetadata{Name: "pkgB"}, "1.0.0")

	merged, err := MergeRulePackages(pkgA, pkgB, "test")
	if err != nil {
		t.Fatalf("MergeRulePackages failed: %v", err)
	}
	if len(merged.Rules) != 2 {
		t.Errorf("expected 2 rules after merge, got %d", len(merged.Rules))
	}

	// Verify original pkgA rules unchanged
	if pkgA.Rules[0].ID != "r1" {
		t.Errorf("pkgA rule ID was modified: %s", pkgA.Rules[0].ID)
	}
}

func TestMergeRulePackages_DefaultTag(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	rules := []*Rule{{ID: "r1", Name: "R", Graph: g}}
	pkg, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "p"}, "1.0.0")
	merged, err := MergeRulePackages(pkg, pkg, "") // empty tag should default
	if err != nil {
		t.Fatalf("MergeRulePackages with empty tag failed: %v", err)
	}
	if len(merged.Rules) != 2 {
		t.Errorf("expected 2 rules, got %d", len(merged.Rules))
	}
}

func TestDiffRulePackages_NoDiff(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	rules := []*Rule{{ID: "r1", Name: "R", Graph: g, Version: 1}}

	pkgA, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "pkg"}, "1.0.0")
	pkgB, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "pkg"}, "1.0.0")

	diff, err := DiffRulePackages(pkgA, pkgB)
	if err != nil {
		t.Fatalf("DiffRulePackages failed: %v", err)
	}
	if diff != "No differences found" {
		t.Errorf("expected 'No differences found', got: %s", diff)
	}
}

func TestDiffRulePackages_AddedRule(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})

	pkgA, _ := ExportRulePackage([]*Rule{{ID: "r1", Name: "R1", Graph: g, Version: 1}}, RulePackageMetadata{Name: "a"}, "1.0.0")
	pkgB, _ := ExportRulePackage([]*Rule{
		{ID: "r1", Name: "R1", Graph: g, Version: 1},
		{ID: "r2", Name: "R2", Graph: g, Version: 1},
	}, RulePackageMetadata{Name: "b"}, "1.0.0")

	diff, err := DiffRulePackages(pkgA, pkgB)
	if err != nil {
		t.Fatalf("DiffRulePackages failed: %v", err)
	}
	if !bytes.Contains([]byte(diff), []byte("+ Rule added: r2")) {
		t.Errorf("expected added rule r2 in diff, got: %s", diff)
	}
}

func TestDiffRulePackages_NodeCountChange(t *testing.T) {
	g1 := NewGraph()
	g1.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})

	g2 := NewGraph()
	g2.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	g2.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag-X"})

	pkgA, _ := ExportRulePackage([]*Rule{{ID: "r1", Name: "R", Graph: g1, Version: 1}}, RulePackageMetadata{Name: "a"}, "1.0.0")
	pkgB, _ := ExportRulePackage([]*Rule{{ID: "r1", Name: "R", Graph: g2, Version: 1}}, RulePackageMetadata{Name: "b"}, "1.0.0")

	diff, err := DiffRulePackages(pkgA, pkgB)
	if err != nil {
		t.Fatalf("DiffRulePackages failed: %v", err)
	}
	if !bytes.Contains([]byte(diff), []byte("~ Rule r1: nodes 1 -> 2")) {
		t.Errorf("expected node count change in diff, got: %s", diff)
	}
}

func TestGetRulePackageMetadata(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n1", RelationType: EdgeTypeConflicts})

	rules := []*Rule{{ID: "r1", Name: "R", Graph: g, Version: 1}}
	pkg, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "meta-test", Author: "author1"}, "2.0.0")

	meta := pkg.GetRulePackageMetadata()
	if meta["name"] != "meta-test" {
		t.Errorf("expected name meta-test, got %v", meta["name"])
	}
	if meta["rule_count"] != 1 {
		t.Errorf("expected rule_count 1, got %v", meta["rule_count"])
	}
	if meta["total_nodes"] != 1 {
		t.Errorf("expected total_nodes 1, got %v", meta["total_nodes"])
	}
	if meta["total_edges"] != 1 {
		t.Errorf("expected total_edges 1, got %v", meta["total_edges"])
	}
}

func TestValidatePackageIntegrity_Alias(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug-A"})
	rules := []*Rule{{ID: "r1", Name: "R", Graph: g}}
	pkg, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "alias-test"}, "1.0.0")
	err := pkg.ValidatePackageIntegrity()
	if err != nil {
		t.Errorf("ValidatePackageIntegrity failed: %v", err)
	}
}

// --- Benchmark tests ---

func Benchmark_PackageExport(b *testing.B) {
	g := buildLargeGraph(1000)
	largeRule := &Rule{ID: "large-rule", Name: "LargeRule", Graph: g, Version: 1}
	rules := make([]*Rule, 1000)
	for i := range rules {
		cr := &Rule{ID: string(rune('A'+i%26)) + string(rune('0'+i%10)) + string(rune('a'+i%26)) + itoa(i),
			Name: "Rule", Graph: buildLargeGraph(10), Version: 1}
		rules[i] = cr
	}
	rules[500] = largeRule
	pkg, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "bench"}, "1.0.0")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := pkg.ToJSON()
		if err != nil {
			b.Fatalf("ToJSON failed: %v", err)
		}
	}
}

func Benchmark_PackageImport(b *testing.B) {
	g := buildLargeGraph(50)
	rules := make([]*Rule, 500)
	for i := range rules {
		rules[i] = &Rule{ID: "r" + itoa(i), Name: "Rule", Graph: g, Version: 1}
	}
	pkg, _ := ExportRulePackage(rules, RulePackageMetadata{Name: "bench"}, "1.0.0")
	data, _ := pkg.ToJSON()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ImportRulePackage(data)
		if err != nil {
			b.Fatalf("ImportRulePackage failed: %v", err)
		}
	}
}

func Benchmark_PackageMerge(b *testing.B) {
	g := buildLargeGraph(50)
	rulesA := make([]*Rule, 500)
	rulesB := make([]*Rule, 500)
	for i := range rulesA {
		r := &Rule{ID: "r" + itoa(i), Name: "Rule", Graph: g, Version: 1}
		rulesA[i] = r
		rulesB[i] = &Rule{ID: "r" + itoa(i), Name: "Rule", Graph: buildLargeGraph(20), Version: 1}
	}
	pkgA, _ := ExportRulePackage(rulesA, RulePackageMetadata{Name: "a"}, "1.0.0")
	pkgB, _ := ExportRulePackage(rulesB, RulePackageMetadata{Name: "b"}, "1.0.0")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := MergeRulePackages(pkgA, pkgB, "bench")
		if err != nil {
			b.Fatalf("MergeRulePackages failed: %v", err)
		}
	}
}

// buildLargeGraph creates a graph with n nodes and n-1 edges (tree structure).
func buildLargeGraph(n int) *Graph {
	g := NewGraph()
	for i := 0; i < n; i++ {
		g.AddNode(&Node{ID: "n" + itoa(i), Type: NodeTypeDrugCondition, Label: "node"})
	}
	for i := 0; i < n-1; i++ {
		g.AddEdge(&Edge{ID: "e" + itoa(i), SourceID: "n" + itoa(i), TargetID: "n" + itoa(i+1), RelationType: EdgeTypeRequires})
	}
	return g
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return string(rune('0'+i/10)) + string(rune('0'+i%10))
}
