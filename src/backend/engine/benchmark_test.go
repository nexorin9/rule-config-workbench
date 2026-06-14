package engine

import (
	"fmt"
	"math/rand"
	"testing"
)

// --- Synthetic data generators ---

// generateRandomGraph creates a graph with n nodes and roughly n*2 edges
func generateRandomGraph(n int, seed int64) *Graph {
	r := rand.New(rand.NewSource(seed))
	g := NewGraph()

	nodeTypes := []NodeType{
		NodeTypeDrugCondition,
		NodeTypeDiagnosisCondition,
		NodeTypeAgeCondition,
		NodeTypeGenderCondition,
		NodeTypeCombination,
	}

	// Add nodes
	for i := 0; i < n; i++ {
		node := &Node{
			ID:    fmt.Sprintf("node_%d", i),
			Type:  nodeTypes[r.Intn(len(nodeTypes))],
			Label: fmt.Sprintf("Node %d", i),
			Conditions: map[string]interface{}{
				"code": fmt.Sprintf("C%05d", r.Intn(100000)),
			},
		}
		g.AddNode(node)
	}

	// Add edges (avoiding obvious cycles during generation)
	edgeTypes := []EdgeType{EdgeTypeRequires, EdgeTypeConflicts, EdgeTypeImplies, EdgeTypeDependsOn}
	edgeCount := 0
	attempts := 0
	for edgeCount < n*2 && attempts < n*10 {
		src := r.Intn(n)
		tgt := r.Intn(n)
		if src != tgt {
			srcID := fmt.Sprintf("node_%d", src)
			tgtID := fmt.Sprintf("node_%d", tgt)
			edge := &Edge{
				ID:           fmt.Sprintf("edge_%d", edgeCount),
				SourceID:     srcID,
				TargetID:     tgtID,
				RelationType: edgeTypes[r.Intn(len(edgeTypes))],
			}
			if g.AddEdge(edge) == nil {
				edgeCount++
			}
		}
		attempts++
	}
	return g
}

// generateRulePackage converts a rule graph map into a RulePackage
func generateRulePackage(ruleCount, nodesPerRule int, seed int64) (*RulePackage, []*Rule) {
	rulesMap := generateRuleSet(ruleCount, nodesPerRule, seed)
	rules := make([]*Rule, 0, len(rulesMap))
	ruleIDs := make([]string, 0, len(rulesMap))
	for rid := range rulesMap {
		ruleIDs = append(ruleIDs, rid)
	}
	for i, rid := range ruleIDs {
		rules = append(rules, &Rule{
			ID:      rid,
			Name:    fmt.Sprintf("Rule %d", i),
			Graph:   rulesMap[rid],
			Version: 1,
		})
	}
	metadata := RulePackageMetadata{
		Name:        "Benchmark Package",
		Description: "Auto-generated for benchmarking",
		Author:      "benchmark",
		Tags:        []string{"benchmark"},
	}
	pkg, _ := ExportRulePackage(rules, metadata, "1.0.0")
	return pkg, rules
}
func generateRuleSet(ruleCount, nodesPerRule int, seed int64) map[string]*Graph {
	r := rand.New(rand.NewSource(seed))
	rules := make(map[string]*Graph, ruleCount)

	edgeTypes := []EdgeType{EdgeTypeRequires, EdgeTypeConflicts, EdgeTypeImplies, EdgeTypeDependsOn}

	for rIdx := 0; rIdx < ruleCount; rIdx++ {
		g := NewGraph()
		ruleID := fmt.Sprintf("rule_%d", rIdx)

		nodeTypes := []NodeType{
			NodeTypeDrugCondition,
			NodeTypeDiagnosisCondition,
			NodeTypeAgeCondition,
			NodeTypeGenderCondition,
			NodeTypeCombination,
		}

		// Add nodes per rule; first node is drug condition for explain matching
		for n := 0; n < nodesPerRule; n++ {
			nodeType := nodeTypes[r.Intn(len(nodeTypes))]
			if n == 0 {
				nodeType = NodeTypeDrugCondition
			}
			node := &Node{
				ID:    fmt.Sprintf("r%d_n%d", rIdx, n),
				Type:  nodeType,
				Label: fmt.Sprintf("Rule%d Node%d", rIdx, n),
				Conditions: map[string]interface{}{
					"code":           fmt.Sprintf("R%dC%05d", rIdx, n),
					"drug_code":      fmt.Sprintf("D%03d", rIdx%50),
					"diagnosis_code": fmt.Sprintf("J%02d", rIdx%10),
				},
			}
			g.AddNode(node)
		}

		// Add edges within rule
		edgesPerRule := nodesPerRule * 2
		edgeAdded := 0
		attempts := 0
		for edgeAdded < edgesPerRule && attempts < edgesPerRule*5 {
			src := r.Intn(nodesPerRule)
			tgt := r.Intn(nodesPerRule)
			if src != tgt {
				srcID := fmt.Sprintf("r%d_n%d", rIdx, src)
				tgtID := fmt.Sprintf("r%d_n%d", rIdx, tgt)
				edge := &Edge{
					ID:           fmt.Sprintf("r%d_e%d", rIdx, edgeAdded),
					SourceID:     srcID,
					TargetID:     tgtID,
					RelationType: edgeTypes[r.Intn(len(edgeTypes))],
				}
				if g.AddEdge(edge) == nil {
					edgeAdded++
				}
			}
			attempts++
		}
		rules[ruleID] = g
	}
	return rules
}

// generateGraphWithCycles creates a graph with intentional cycles for testing
func generateGraphWithCycles(size int, cycleRatio float64, seed int64) *Graph {
	g := generateRandomGraph(size, seed)
	nodes := g.GetAllNodes()
	if len(nodes) >= 3 {
		cycleCount := int(float64(len(nodes)) * cycleRatio)
		for i := 0; i < cycleCount && i+2 < len(nodes); i++ {
			src := nodes[i].ID
			mid := nodes[i+1].ID
			dst := nodes[i+2].ID
			g.AddEdge(&Edge{ID: fmt.Sprintf("cycle_edge_%d", i), SourceID: src, TargetID: mid, RelationType: EdgeTypeRequires})
			g.AddEdge(&Edge{ID: fmt.Sprintf("cycle_edge_%d_back", i), SourceID: mid, TargetID: dst, RelationType: EdgeTypeRequires})
			g.AddEdge(&Edge{ID: fmt.Sprintf("cycle_edge_%d_close", i), SourceID: dst, TargetID: src, RelationType: EdgeTypeRequires})
		}
	}
	return g
}

// generateExplainTestCases creates test cases for explain benchmarking
func generateExplainTestCases(count int, seed int64) []ExplainRequest {
	r := rand.New(rand.NewSource(seed))
	cases := make([]ExplainRequest, count)
	drugCodes := []string{"D001", "D002", "D003", "D004", "D005"}
	diagCodes := []string{"J00", "J01", "J02", "J03", "J10"}
	genders := []string{"M", "F"}

	for i := 0; i < count; i++ {
		cases[i] = ExplainRequest{
			DrugCode:      drugCodes[r.Intn(len(drugCodes))],
			DiagnosisCode: diagCodes[r.Intn(len(diagCodes))],
			PatientAge:    r.Intn(80) + 10,
			PatientGender: genders[r.Intn(len(genders))],
			ProvinceCode:  "BJ",
		}
	}
	return cases
}

// --- Benchmark: Cycle Detection ---

func Benchmark_CycleDetection_100(b *testing.B) {
	g := generateRandomGraph(100, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.DetectAllCycles()
	}
}

func Benchmark_CycleDetection_500(b *testing.B) {
	g := generateRandomGraph(500, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.DetectAllCycles()
	}
}

func Benchmark_CycleDetection_1000(b *testing.B) {
	g := generateRandomGraph(1000, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.DetectAllCycles()
	}
}

func Benchmark_CycleDetection_1000_WithCycles(b *testing.B) {
	g := generateGraphWithCycles(1000, 0.1, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.DetectAllCycles()
	}
}

// --- Benchmark: Conflict Detection ---

func Benchmark_ConflictDetection_100(b *testing.B) {
	rules := generateRuleSet(100, 10, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		DetectAllConflicts(rules)
	}
}

func Benchmark_ConflictDetection_500(b *testing.B) {
	rules := generateRuleSet(500, 10, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		DetectAllConflicts(rules)
	}
}

func Benchmark_ConflictDetection_1000(b *testing.B) {
	rules := generateRuleSet(1000, 10, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		DetectAllConflicts(rules)
	}
}

// --- Benchmark: Explain Generation ---

func Benchmark_ExplainGeneration_100(b *testing.B) {
	// Build a rule map and register in globalRuleGraphs
	rules := generateRuleSet(100, 10, 42)
	// Register first 50 rules globally for matching
	for ruleID, g := range rules {
		if len(globalRuleGraphs) >= 50 {
			break
		}
		globalRuleGraphs[ruleID] = g
	}

	cases := generateExplainTestCases(100, 42)
	patient := &PatientInfo{Age: 45, Gender: "M"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := cases[i%len(cases)]
		req := &ExplainRequest{
			DrugCode:      c.DrugCode,
			DiagnosisCode: c.DiagnosisCode,
			PatientAge:    c.PatientAge,
			PatientGender: c.PatientGender,
			ProvinceCode:  c.ProvinceCode,
		}
		Explain(req, patient)
	}
}

// --- Benchmark: Package Export ---

func Benchmark_PackageExport_100(b *testing.B) {
	pkg, rules := generateRulePackage(100, 10, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ExportRulePackage(rules, pkg.Metadata, pkg.Version)
	}
}

func Benchmark_PackageExport_1000(b *testing.B) {
	pkg, rules := generateRulePackage(1000, 10, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ExportRulePackage(rules, pkg.Metadata, pkg.Version)
	}
}

// --- Benchmark: Graph Serialization ---

func Benchmark_Serialization_1000(b *testing.B) {
	g := generateRandomGraph(1000, 42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = g.SerializeToJSON()
	}
}

func Benchmark_Deserialization_1000(b *testing.B) {
	g := generateRandomGraph(1000, 42)
	data, _ := g.SerializeToJSON()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = DeserializeFromJSON(data)
	}
}

// --- Performance scaling benchmarks ---

func Benchmark_Scaling_CycleDetection(b *testing.B) {
	sizes := []int{100, 500, 1000}
	seeds := []int64{1, 2, 3}

	for _, size := range sizes {
		for _, seed := range seeds {
			g := generateRandomGraph(size, seed)
			name := fmt.Sprintf("nodes=%d_seed=%d", size, seed)
			b.Run(name, func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					g.DetectAllCycles()
				}
			})
		}
	}
}

func Benchmark_Scaling_ConflictDetection(b *testing.B) {
	ruleCounts := []int{100, 500, 1000}
	seeds := []int64{1, 2, 3}

	for _, count := range ruleCounts {
		for _, seed := range seeds {
			rules := generateRuleSet(count, 10, seed)
			name := fmt.Sprintf("rules=%d_seed=%d", count, seed)
			b.Run(name, func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					DetectAllConflicts(rules)
				}
			})
		}
	}
}

// --- Smoke test ---

func TestBenchmarkSmoke(t *testing.T) {
	t.Log("Running smoke test for benchmark helpers...")

	// Test data generators
	g100 := generateRandomGraph(100, 42)
	if g100.NodeCount() == 0 {
		t.Error("generateRandomGraph produced empty graph")
	}

	rules10 := generateRuleSet(10, 5, 42)
	if len(rules10) != 10 {
		t.Errorf("expected 10 rules, got %d", len(rules10))
	}

	cycles := generateGraphWithCycles(100, 0.1, 42)
	if cycles.NodeCount() == 0 {
		t.Error("generateGraphWithCycles produced empty graph")
	}

	cases := generateExplainTestCases(20, 42)
	if len(cases) != 20 {
		t.Errorf("expected 20 test cases, got %d", len(cases))
	}

	// Smoke test: run cycle detection on small graph
	cycles.DetectAllCycles()

	// Smoke test: conflict detection
	report := DetectAllConflicts(rules10)
	if report == nil {
		t.Error("DetectAllConflicts returned nil")
	}

	// Smoke test: serialization
	_, err := g100.SerializeToJSON()
	if err != nil {
		t.Errorf("SerializeToJSON failed: %v", err)
	}

	// Smoke test: explain
	for ruleID, g := range rules10 {
		globalRuleGraphs[ruleID] = g
		break
	}
	patient := &PatientInfo{Age: 45, Gender: "M"}
	req := &ExplainRequest{DrugCode: "D001", DiagnosisCode: "J00", PatientAge: 45, PatientGender: "M", ProvinceCode: "BJ"}
	resp := Explain(req, patient)
	if resp == nil {
		t.Error("Explain returned nil")
	}

	t.Log("All smoke tests passed")
}