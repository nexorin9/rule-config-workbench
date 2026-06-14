package engine

import (
	"testing"
)

func TestComputeNodeMatchScore(t *testing.T) {
	// Happy path: exact drug match
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag X", Conditions: map[string]interface{}{"diagnosis_code": "DX01"}})
	rule := &Rule{ID: "rule1", Name: "Test Rule", Graph: g}
	RegisterRuleGraph("rule1", g)

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	if score <= 0 {
		t.Errorf("expected positive score for exact match, got %.2f", score)
	}
	if len(results) != 2 {
		t.Errorf("expected 2 node results, got %d", len(results))
	}
}

func TestComputeNodeMatchScorePartialMatch(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	rule := &Rule{ID: "rule1", Name: "Partial Match Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, _ := ComputeNodeMatchScore(input)
	if score != 1.0 {
		t.Errorf("expected 1.0 for exact drug code match, got %.2f", score)
	}
}

func TestComputeNodeMatchScoreAgeCondition(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeAgeCondition, Label: "age>60", Conditions: map[string]interface{}{"min_age": 60.0}})
	rule := &Rule{ID: "rule1", Name: "Age Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    70,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	if score <= 0 {
		t.Errorf("expected positive score for age match, got %.2f", score)
	}
	for _, r := range results {
		if r.NodeID == "n1" && r.Score != 1.0 {
			t.Errorf("expected age node score 1.0, got %.2f", r.Score)
		}
	}
}

func TestComputeNodeMatchScoreAgeConditionFails(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeAgeCondition, Label: "age>60", Conditions: map[string]interface{}{"min_age": 60.0}})
	rule := &Rule{ID: "rule1", Name: "Age Rule Fail", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    30, // below min_age 60
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	for _, r := range results {
		if r.NodeID == "n1" && r.Matched {
			t.Errorf("expected age node not matched for age 30 < min_age 60, got matched=true")
		}
	}
	if score != 0 {
		t.Errorf("expected zero score when no nodes matched, got %.2f", score)
	}
}

func TestComputeNodeMatchScoreGenderCondition(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeGenderCondition, Label: "female only", Conditions: map[string]interface{}{"gender": "F"}})
	rule := &Rule{ID: "rule1", Name: "Gender Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "F",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	if score != 1.0 {
		t.Errorf("expected 1.0 for gender match, got %.2f", score)
	}
	for _, r := range results {
		if r.NodeID == "n1" && !r.Matched {
			t.Errorf("expected gender node matched for F/F, got matched=false")
		}
	}
}

func TestComputeNodeMatchScoreGenderConditionFails(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeGenderCondition, Label: "female only", Conditions: map[string]interface{}{"gender": "F"}})
	rule := &Rule{ID: "rule1", Name: "Gender Rule Fail", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "M", // mismatch
		Rule:               rule,
	}

	score, _ := ComputeNodeMatchScore(input)
	if score != 0 {
		t.Errorf("expected zero score for gender mismatch, got %.2f", score)
	}
}

func TestComputeNodeMatchScoreCombinationNode(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeCombination, Label: "combined", Conditions: map[string]interface{}{"cond1": "val1", "cond2": "val2"}})
	rule := &Rule{ID: "rule1", Name: "Combination Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	if score <= 0 {
		t.Errorf("expected positive score for combination node, got %.2f", score)
	}
	for _, r := range results {
		if r.NodeID == "n1" && r.Score == 0 {
			t.Errorf("expected non-zero score for combination node, got 0")
		}
	}
}

func TestComputeNodeMatchScoreNilInput(t *testing.T) {
	score, results := ComputeNodeMatchScore(nil)
	if score != 0 || results != nil {
		t.Error("expected zero score and nil results for nil input")
	}
}

func TestComputeNodeMatchScoreNilRule(t *testing.T) {
	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               nil,
	}
	score, results := ComputeNodeMatchScore(input)
	if score != 0 || results != nil {
		t.Error("expected zero score and nil results for nil rule")
	}
}

func TestComputeEdgeMatchScore(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag X", Conditions: map[string]interface{}{"diagnosis_code": "DX01"}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	rule := &Rule{ID: "rule1", Name: "Edge Test Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	_, nodeResults := ComputeNodeMatchScore(input)
	score, edgeResults := ComputeEdgeMatchScore(input, nodeResults)
	if score <= 0 {
		t.Errorf("expected positive edge score for matched source and target, got %.2f", score)
	}
	if len(edgeResults) != 1 {
		t.Errorf("expected 1 edge result, got %d", len(edgeResults))
	}
	for _, er := range edgeResults {
		if er.EdgeID == "e1" && !er.SourceMatched {
			t.Errorf("expected source matched for e1")
		}
		if er.EdgeID == "e1" && !er.TargetMatched {
			t.Errorf("expected target matched for e1")
		}
	}
}

func TestComputeEdgeMatchScorePartialMatch(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag X", Conditions: map[string]interface{}{"diagnosis_code": "DX99"}}) // no match
	g.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	rule := &Rule{ID: "rule1", Name: "Partial Edge Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	_, nodeResults := ComputeNodeMatchScore(input)
	score, edgeResults := ComputeEdgeMatchScore(input, nodeResults)
	// only source matched, target not matched
	if score <= 0 {
		t.Errorf("expected non-zero score for partial edge match, got %.2f", score)
	}
	for _, er := range edgeResults {
		if er.EdgeID == "e1" && er.SourceMatched && !er.TargetMatched && er.Score != 0.3 {
			t.Errorf("expected partial match score 0.3, got %.2f", er.Score)
		}
	}
}

func TestComputeEdgeMatchScoreNilInput(t *testing.T) {
	score, results := ComputeEdgeMatchScore(nil, nil)
	if score != 0 || results != nil {
		t.Error("expected zero score and nil results for nil input")
	}
}

func TestComputeOverallConfidence(t *testing.T) {
	tests := []struct {
		nodeScore float64
		edgeScore float64
		expected float64
	}{
		{1.0, 1.0, 1.0},
		{0.5, 0.5, 0.5},
		{0.0, 0.0, 0.0},
		{1.0, 0.0, 0.7},
		{0.0, 1.0, 0.3},
	}

	for _, tc := range tests {
		result := ComputeOverallConfidence(tc.nodeScore, tc.edgeScore)
		if result != tc.expected {
			t.Errorf("ComputeOverallConfidence(%.2f, %.2f): expected %.2f, got %.2f",
				tc.nodeScore, tc.edgeScore, tc.expected, result)
		}
	}
}

func TestComputeOverallConfidenceCapAtOne(t *testing.T) {
	result := ComputeOverallConfidence(1.0, 1.0)
	if result != 1.0 {
		t.Errorf("expected result capped at 1.0, got %.2f", result)
	}
}

func TestComputeOverallConfidenceCapAtZero(t *testing.T) {
	result := ComputeOverallConfidence(-0.5, -0.5)
	if result != 0.0 {
		t.Errorf("expected result capped at 0.0, got %.2f", result)
	}
}

func TestRankRulesByConfidence(t *testing.T) {
	g1 := NewGraph()
	g1.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g2 := NewGraph()
	g2.AddNode(&Node{ID: "n2", Type: NodeTypeDrugCondition, Label: "drug B", Conditions: map[string]interface{}{"drug_code": "D002"}})
	g3 := NewGraph()
	g3.AddNode(&Node{ID: "n3", Type: NodeTypeDrugCondition, Label: "drug C", Conditions: map[string]interface{}{"drug_code": "D003"}})

	rule1 := &Rule{ID: "rule1", Name: "Rule One", Graph: g1}
	rule2 := &Rule{ID: "rule2", Name: "Rule Two", Graph: g2}
	rule3 := &Rule{ID: "rule3", Name: "Rule Three", Graph: g3}

	inputs := []*ScoringInput{
		{QueryDrugCode: "D001", QueryDiagnosisCode: "", QueryPatientAge: 45, QueryPatientGender: "M", Rule: rule1},
		{QueryDrugCode: "D002", QueryDiagnosisCode: "", QueryPatientAge: 45, QueryPatientGender: "M", Rule: rule2},
		{QueryDrugCode: "D003", QueryDiagnosisCode: "", QueryPatientAge: 45, QueryPatientGender: "M", Rule: rule3},
	}

	scores := RankRulesByConfidence(inputs)
	if len(scores) != 3 {
		t.Errorf("expected 3 scores, got %d", len(scores))
	}

	// Scores should be sorted descending by overall score
	for i := 0; i < len(scores)-1; i++ {
		if scores[i].OverallScore < scores[i+1].OverallScore {
			t.Errorf("scores not sorted descending: scores[%d]=%.2f > scores[%d]=%.2f",
				i, scores[i].OverallScore, i+1, scores[i+1].OverallScore)
		}
	}

	// Ranks should be 1, 2, 3
	for i, cs := range scores {
		if cs.Rank != i+1 {
			t.Errorf("expected rank %d, got %d", i+1, cs.Rank)
		}
	}
}

func TestRankRulesByConfidenceNilInput(t *testing.T) {
	scores := RankRulesByConfidence(nil)
	if scores != nil {
		t.Error("expected nil for nil input")
	}
}

func TestRankRulesByConfidenceWithNilRule(t *testing.T) {
	inputs := []*ScoringInput{
		nil,
		{QueryDrugCode: "D001", QueryDiagnosisCode: "", QueryPatientAge: 45, QueryPatientGender: "M", Rule: nil},
	}
	scores := RankRulesByConfidence(inputs)
	if len(scores) != 0 {
		t.Errorf("expected 0 scores when all inputs are nil/invalid, got %d", len(scores))
	}
}

func TestGetTopKRules(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "D001"}})

	var inputs []*ScoringInput
	for i := 1; i <= 10; i++ {
		rule := &Rule{ID: "rule", Name: "Rule", Graph: g}
		inputs = append(inputs, &ScoringInput{
			QueryDrugCode: "D001", QueryDiagnosisCode: "", QueryPatientAge: 45, QueryPatientGender: "M", Rule: rule,
		})
	}

	scores := RankRulesByConfidence(inputs)

	top3 := GetTopKRules(scores, 3)
	if len(top3) != 3 {
		t.Errorf("expected top 3 rules, got %d", len(top3))
	}

	top0 := GetTopKRules(scores, 0)
	if len(top0) != 10 {
		t.Errorf("expected 10 rules for k=0 (defaults to 10), got %d", len(top0))
	}

	top100 := GetTopKRules(scores, 100)
	if len(top100) != 10 {
		t.Errorf("expected 10 rules for k=100 (capped at len), got %d", len(top100))
	}
}

func TestGenerateConfidenceExplanation(t *testing.T) {
	cs := &ConfidenceScore{
		RuleID:         "rule1",
		RuleName:       "Test Rule",
		NodeMatchScore:  0.8,
		EdgeMatchScore:  0.6,
		OverallScore:   0.74,
		MatchDetails:   "node=0.80 edge=0.60",
		Rank:           1,
		ContributingFactors: []string{"exact drug match", "age condition met"},
	}

	exp := GenerateConfidenceExplanation(cs)
	if exp == "" {
		t.Error("expected non-empty explanation")
	}

	csNil := GenerateConfidenceExplanation(nil)
	if csNil != "" {
		t.Error("expected empty string for nil confidence score")
	}
}

func TestAddContributingFactor(t *testing.T) {
	cs := &ConfidenceScore{
		RuleID:       "rule1",
		RuleName:     "Test",
		OverallScore: 0.5,
	}

	if len(cs.ContributingFactors) != 0 {
		t.Errorf("expected 0 factors initially, got %d", len(cs.ContributingFactors))
	}

	cs.AddContributingFactor("factor 1")
	cs.AddContributingFactor("factor 2")

	if len(cs.ContributingFactors) != 2 {
		t.Errorf("expected 2 factors after adding, got %d", len(cs.ContributingFactors))
	}
}

func TestScoringInputDrugCodePartialMatch(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001_extra"}})
	rule := &Rule{ID: "rule1", Name: "Partial Match Rule", Graph: g}

	// Node has D001_extra, query has D001 — "D001" is contained in "D001_extra"
	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	// partial match should give 0.6
	for _, r := range results {
		if r.NodeID == "n1" && r.Score != 0.6 {
			t.Errorf("expected partial match score 0.6, got %.2f", r.Score)
		}
	}
	_ = score // use score to avoid unused variable
}

func TestComputeNodeMatchScoreNoNodesMatched(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	rule := &Rule{ID: "rule1", Name: "No Match Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D999", // no match
		QueryDiagnosisCode: "DX99",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	if score != 0 {
		t.Errorf("expected zero score when no nodes matched, got %.2f", score)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
	for _, r := range results {
		if r.Matched {
			t.Error("expected no matched nodes")
		}
	}
}

func TestEdgeMatchScoreEdgeTypeScoring(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag", Conditions: map[string]interface{}{"diagnosis_code": "DX01"}})
	// Add all edge types
	g.AddEdge(&Edge{ID: "e_requires", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e_conflicts", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeConflicts})
	g.AddEdge(&Edge{ID: "e_implies", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeImplies})
	g.AddEdge(&Edge{ID: "e_depends", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeDependsOn})
	rule := &Rule{ID: "rule1", Name: "Edge Types Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	_, nodeResults := ComputeNodeMatchScore(input)
	_, edgeResults := ComputeEdgeMatchScore(input, nodeResults)

	edgeScores := make(map[string]float64)
	for _, er := range edgeResults {
		edgeScores[er.EdgeID] = er.Score
	}

	// When both source and target matched, scores should differ by edge type
	if edgeScores["e_requires"] != 1.2 {
		t.Errorf("expected e_requires score 1.2, got %.2f", edgeScores["e_requires"])
	}
	if edgeScores["e_conflicts"] != 1.0 {
		t.Errorf("expected e_conflicts score 1.0, got %.2f", edgeScores["e_conflicts"])
	}
	if edgeScores["e_implies"] != 0.8 {
		t.Errorf("expected e_implies score 0.8, got %.2f", edgeScores["e_implies"])
	}
	if edgeScores["e_depends"] != 0.7 {
		t.Errorf("expected e_depends score 0.7, got %.2f", edgeScores["e_depends"])
	}
}

func TestScoringEmptyRule(t *testing.T) {
	g := NewGraph()
	rule := &Rule{ID: "rule1", Name: "Empty Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    45,
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	if score != 0 {
		t.Errorf("expected zero score for empty graph, got %.2f", score)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty graph, got %d", len(results))
	}
	_ = results
}

func TestScoringMultipleNodesPartial(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag X", Conditions: map[string]interface{}{"diagnosis_code": "DX99"}}) // no match
	g.AddNode(&Node{ID: "n3", Type: NodeTypeAgeCondition, Label: "age>18", Conditions: map[string]interface{}{"min_age": 18.0}})             // matches
	rule := &Rule{ID: "rule1", Name: "Multi Node Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001", // matches n1
		QueryDiagnosisCode: "DX01", // doesn't match n2
		QueryPatientAge:    30,     // matches n3
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	if score <= 0 {
		t.Errorf("expected positive score for partial match, got %.2f", score)
	}
	// 2 out of 3 nodes matched: (1.0 + 0 + 1.0) / 3 ≈ 0.67
	if score < 0.5 || score > 0.8 {
		t.Errorf("expected score around 0.67 for 2/3 matches, got %.2f", score)
	}

	matchedCount := 0
	for _, r := range results {
		if r.Matched {
			matchedCount++
		}
	}
	if matchedCount != 2 {
		t.Errorf("expected 2 matched nodes, got %d", matchedCount)
	}
}

func TestRankRulesByConfidenceAllSameScore(t *testing.T) {
	// When all rules have same score, rank order is arbitrary but ranks must be sequential
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "D001"}})

	inputs := []*ScoringInput{
		{QueryDrugCode: "D999", QueryDiagnosisCode: "", QueryPatientAge: 45, QueryPatientGender: "M", Rule: &Rule{ID: "r1", Name: "R1", Graph: g}},
		{QueryDrugCode: "D999", QueryDiagnosisCode: "", QueryPatientAge: 45, QueryPatientGender: "M", Rule: &Rule{ID: "r2", Name: "R2", Graph: g}},
		{QueryDrugCode: "D999", QueryDiagnosisCode: "", QueryPatientAge: 45, QueryPatientGender: "M", Rule: &Rule{ID: "r3", Name: "R3", Graph: g}},
	}

	scores := RankRulesByConfidence(inputs)
	for i, cs := range scores {
		if cs.Rank != i+1 {
			t.Errorf("expected rank %d, got %d", i+1, cs.Rank)
		}
	}
}

func TestGetTopKRulesEmptyScores(t *testing.T) {
	topK := GetTopKRules([]*ConfidenceScore{}, 5)
	if len(topK) != 0 {
		t.Errorf("expected 0 for empty scores, got %d", len(topK))
	}
}

func TestComputeNodeMatchScoreMaxAge(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeAgeCondition, Label: "age<80", Conditions: map[string]interface{}{"max_age": 80.0}})
	rule := &Rule{ID: "rule1", Name: "Max Age Rule", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    70, // within max
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, results := ComputeNodeMatchScore(input)
	if score != 1.0 {
		t.Errorf("expected 1.0 for age within max, got %.2f", score)
	}
	for _, r := range results {
		if r.NodeID == "n1" && r.Score != 1.0 {
			t.Errorf("expected max age node score 1.0, got %.2f", r.Score)
		}
	}
}

func TestComputeNodeMatchScoreMaxAgeFails(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeAgeCondition, Label: "age<80", Conditions: map[string]interface{}{"max_age": 80.0}})
	rule := &Rule{ID: "rule1", Name: "Max Age Rule Fail", Graph: g}

	input := &ScoringInput{
		QueryDrugCode:      "D001",
		QueryDiagnosisCode: "DX01",
		QueryPatientAge:    90, // exceeds max
		QueryPatientGender: "M",
		Rule:               rule,
	}

	score, _ := ComputeNodeMatchScore(input)
	if score != 0 {
		t.Errorf("expected 0 for age exceeding max, got %.2f", score)
	}
}