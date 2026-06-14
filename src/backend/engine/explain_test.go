package engine

import (
	"testing"
)

func TestFindMatchingRules(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g.AddNode(&Node{ID: "n2", Type: NodeTypeDiagnosisCondition, Label: "diag X", Conditions: map[string]interface{}{"diagnosis_code": "DX01"}})
	g.AddNode(&Node{ID: "n3", Type: NodeTypeAgeCondition, Label: "age>60", Conditions: map[string]interface{}{"min_age": 60.0}})
	RegisterRuleGraph("rule1", g)

	candidates := FindMatchingRules("D001", "DX01")
	if len(candidates) == 0 {
		t.Error("expected rule1 to match D001")
	}
	if len(FindMatchingRules("D999", "DX99")) > 0 {
		t.Error("expected no match for unknown codes")
	}
}

func TestMatchConditions(t *testing.T) {
	node := &Node{
		ID:    "n1",
		Type:  NodeTypeAgeCondition,
		Label: "age>18",
		Conditions: map[string]interface{}{
			"min_age": 18.0,
			"max_age": 80.0,
			"gender":  "M",
		},
	}
	patient := &PatientInfo{Age: 30, Gender: "M"}
	if !MatchConditions(node, patient) {
		t.Error("expected conditions to match for age 30 M")
	}

	patient2 := &PatientInfo{Age: 10, Gender: "M"}
	if MatchConditions(node, patient2) {
		t.Error("expected age 10 to fail min_age 18")
	}

	patient3 := &PatientInfo{Age: 30, Gender: "F"}
	if MatchConditions(node, patient3) {
		t.Error("expected gender F to fail")
	}
}

func TestBackwardReasoning(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "drug1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g.AddNode(&Node{ID: "age1", Type: NodeTypeAgeCondition, Label: "age>60", Conditions: map[string]interface{}{"min_age": 60.0}})
	g.AddNode(&Node{ID: "comb1", Type: NodeTypeCombination, Label: "requires both", Conditions: map[string]interface{}{}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "drug1", TargetID: "age1", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "age1", TargetID: "comb1", RelationType: EdgeTypeRequires})
	RegisterRuleGraph("rule_backward", g)

	patient := &PatientInfo{Age: 70, Gender: "M"}
	path := BackwardReasoning(g, "drug1", patient)

	if len(path) == 0 {
		t.Error("expected non-empty path from backward reasoning")
	}
	found := false
	for _, n := range path {
		if n.NodeID == "drug1" {
			found = true
			break
		}
	}
	if !found {
		t.Error("trigger node drug1 not found in path")
	}
}

func TestBackwardReasoningWithUnsatisfiedPrerequisites(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "drug1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g.AddNode(&Node{ID: "age1", Type: NodeTypeAgeCondition, Label: "age>60", Conditions: map[string]interface{}{"min_age": 60.0}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "drug1", TargetID: "age1", RelationType: EdgeTypeRequires})
	RegisterRuleGraph("rule_unsatisfied", g)

	patient := &PatientInfo{Age: 30, Gender: "M"}
	path := BackwardReasoning(g, "drug1", patient)

	if len(path) == 0 {
		t.Error("expected path even with unsatisfied prerequisite")
	}
	for _, n := range path {
		if n.NodeID == "age1" && n.ConditionsMet {
			t.Error("expected age1 ConditionsMet=false for patient age 30")
		}
	}
}

func TestFilterApplicableRules(t *testing.T) {
	g1 := NewGraph()
	g1.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "DMULTI001_X7Z2"}})
	g1.AddNode(&Node{ID: "n2", Type: NodeTypeAgeCondition, Label: "age>60", Conditions: map[string]interface{}{"min_age": 60.0}})
	g1.AddEdge(&Edge{ID: "e1", SourceID: "n1", TargetID: "n2", RelationType: EdgeTypeRequires})
	RegisterRuleGraph("rule_A", g1)

	g2 := NewGraph()
	g2.AddNode(&Node{ID: "n3", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "D002"}})
	RegisterRuleGraph("rule_B", g2)

	candidates := []string{"rule_A", "rule_B"}
	patient := &PatientInfo{Age: 70, Gender: "M"}
	applicable := FilterApplicableRules(candidates, patient)
	if len(applicable) != 2 {
		t.Errorf("expected 2 applicable rules, got %d", len(applicable))
	}

	patientYoung := &PatientInfo{Age: 30, Gender: "M"}
	applicableYoung := FilterApplicableRules(candidates, patientYoung)
	if len(applicableYoung) != 1 || applicableYoung[0] != "rule_B" {
		t.Errorf("expected only rule_B for young patient, got %v", applicableYoung)
	}
}

func TestRankRulesByRelevance(t *testing.T) {
	g1 := NewGraph()
	g1.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	g1.AddNode(&Node{ID: "n2", Type: NodeTypeAgeCondition, Label: "age>60", Conditions: map[string]interface{}{"min_age": 60.0}})
	RegisterRuleGraph("rule_rich", g1)

	g2 := NewGraph()
	g2.AddNode(&Node{ID: "n3", Type: NodeTypeDrugCondition, Label: "drug A", Conditions: map[string]interface{}{"drug_code": "D001"}})
	RegisterRuleGraph("rule_sparse", g2)

	candidates := []string{"rule_rich", "rule_sparse"}
	ranked := RankRulesByRelevance(candidates, "D001", "")

	if len(ranked) != 2 {
		t.Fatalf("expected 2 ranked rules, got %d", len(ranked))
	}
	if ranked[0] != "rule_rich" {
		t.Errorf("expected rule_rich to be ranked first, got %s", ranked[0])
	}
}

func TestGetTopMatchingRule(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "D001"}})
	RegisterRuleGraph("best_rule", g)

	top := GetTopMatchingRule([]string{"best_rule"})
	if top != "best_rule" {
		t.Errorf("expected best_rule, got %s", top)
	}

	empty := GetTopMatchingRule([]string{})
	if empty != "" {
		t.Error("expected empty string for no candidates")
	}
}

func TestCollectAncestorNodes(t *testing.T) {
	g := NewGraph()
	g.AddNode(&Node{ID: "root", Type: NodeTypeDrugCondition, Label: "root drug", Conditions: map[string]interface{}{}})
	g.AddNode(&Node{ID: "mid", Type: NodeTypeAgeCondition, Label: "age constraint", Conditions: map[string]interface{}{}})
	g.AddNode(&Node{ID: "leaf", Type: NodeTypeCombination, Label: "combo", Conditions: map[string]interface{}{}})
	g.AddEdge(&Edge{ID: "e1", SourceID: "mid", TargetID: "root", RelationType: EdgeTypeRequires})
	g.AddEdge(&Edge{ID: "e2", SourceID: "leaf", TargetID: "mid", RelationType: EdgeTypeDependsOn})
	RegisterRuleGraph("rule_ancestor", g)

	visited := make(map[string]bool)
	ancestors := g.CollectAncestorNodes("root", visited)

	if len(ancestors) == 0 {
		t.Error("expected ancestors for root node")
	}
	found := false
	for _, a := range ancestors {
		if a == "mid" || a == "leaf" {
			found = true
		}
	}
	if !found {
		t.Error("expected mid and/or leaf in ancestors")
	}
}

func TestValidateRequest(t *testing.T) {
	req := &ExplainRequest{DrugCode: "D001", DiagnosisCode: "DX01", PatientAge: 30}
	if err := ValidateRequest(req); err != nil {
		t.Errorf("expected no error for valid request, got %v", err)
	}

	emptyReq := &ExplainRequest{}
	if ValidateRequest(emptyReq) == nil {
		t.Error("expected error for empty drug and diagnosis codes")
	}

	badAgeReq := &ExplainRequest{DrugCode: "D001", PatientAge: 200}
	if ValidateRequest(badAgeReq) == nil {
		t.Error("expected error for age out of range")
	}
}

func TestFormatDrugRestriction(t *testing.T) {
	node := &Node{
		ID:    "n1",
		Type:  NodeTypeDrugCondition,
		Label: "阿司匹林限制",
		Conditions: map[string]interface{}{
			"drug_code":    "N02BA01",
			"drug_name":    "阿司匹林",
			"indication":   "用于抑制血小板聚集",
			"restriction": "限二级以上医院使用",
		},
	}
	text := FormatDrugRestriction(node)
	if text == "" {
		t.Fatal("FormatDrugRestriction returned empty string")
	}
	if !containsStr(text, "阿司匹林") {
		t.Errorf("expected drug name in output, got: %s", text)
	}
	if !containsStr(text, "N02BA01") {
		t.Errorf("expected drug code in output, got: %s", text)
	}
	if !containsStr(text, "适应症") {
		t.Errorf("expected indication in output, got: %s", text)
	}
}

func TestFormatDrugRestriction_WrongType(t *testing.T) {
	node := &Node{
		ID:    "n1",
		Type:  NodeTypeDiagnosisCondition,
		Label: "诊断节点",
	}
	if got := FormatDrugRestriction(node); got != "" {
		t.Errorf("expected empty for non-drug node, got: %s", got)
	}
}

func TestFormatDiagnosisRequirement(t *testing.T) {
	node := &Node{
		ID:    "n2",
		Type:  NodeTypeDiagnosisCondition,
		Label: "糖尿病诊断要求",
		Conditions: map[string]interface{}{
			"diagnosis_code": "E11",
			"diagnosis_name": "2型糖尿病",
			"severity":       "chronic",
		},
	}
	text := FormatDiagnosisRequirement(node)
	if text == "" {
		t.Fatal("FormatDiagnosisRequirement returned empty string")
	}
	if !containsStr(text, "E11") {
		t.Errorf("expected diagnosis code in output, got: %s", text)
	}
	if !containsStr(text, "2型糖尿病") {
		t.Errorf("expected diagnosis name in output, got: %s", text)
	}
}

func TestFormatDiagnosisRequirement_WrongType(t *testing.T) {
	node := &Node{
		ID:    "n1",
		Type:  NodeTypeDrugCondition,
	}
	if got := FormatDiagnosisRequirement(node); got != "" {
		t.Errorf("expected empty for non-diagnosis node, got: %s", got)
	}
}

func TestFormatAgeGenderLimit_Age(t *testing.T) {
	node := &Node{
		ID:    "n3",
		Type:  NodeTypeAgeCondition,
		Label: "年龄限制",
		Conditions: map[string]interface{}{
			"min_age": float64(18),
			"max_age": float64(65),
		},
	}
	text := FormatAgeGenderLimit(node)
	if text == "" {
		t.Fatal("FormatAgeGenderLimit returned empty string for age condition")
	}
	if !containsStr(text, "18") || !containsStr(text, "65") {
		t.Errorf("expected age range in output, got: %s", text)
	}
}

func TestFormatAgeGenderLimit_Gender(t *testing.T) {
	node := &Node{
		ID:    "n5",
		Type:  NodeTypeGenderCondition,
		Label: "性别限制",
		Conditions: map[string]interface{}{
			"gender": "F",
		},
	}
	text := FormatAgeGenderLimit(node)
	if text == "" {
		t.Fatal("FormatAgeGenderLimit returned empty for gender condition")
	}
	if !containsStr(text, "女性") {
		t.Errorf("expected female label in output, got: %s", text)
	}
}

func TestFormatAgeGenderLimit_Male(t *testing.T) {
	node := &Node{
		ID:    "n6",
		Type:  NodeTypeGenderCondition,
		Label: "性别限制",
		Conditions: map[string]interface{}{
			"gender": "M",
		},
	}
	text := FormatAgeGenderLimit(node)
	if !containsStr(text, "男性") {
		t.Errorf("expected male label in output, got: %s", text)
	}
}

func TestFormatAgeGenderLimit_WrongType(t *testing.T) {
	node := &Node{
		ID:   "n1",
		Type: NodeTypeDrugCondition,
	}
	if got := FormatAgeGenderLimit(node); got != "" {
		t.Errorf("expected empty for non-age/gender node, got: %s", got)
	}
}

func TestFormatCombinationCondition(t *testing.T) {
	node := &Node{
		ID:    "n7",
		Type:  NodeTypeCombination,
		Label: "联合用药检测",
		Conditions: map[string]interface{}{
			"drug_a":        "华法林",
			"drug_b":        "阿司匹林",
			"relation":      "不应同时使用",
			"adverse_effect": "出血风险增加",
		},
	}
	text := FormatCombinationCondition(node)
	if text == "" {
		t.Fatal("FormatCombinationCondition returned empty string")
	}
	if !containsStr(text, "华法林") || !containsStr(text, "阿司匹林") {
		t.Errorf("expected both drugs in output, got: %s", text)
	}
	if !containsStr(text, "出血风险增加") {
		t.Errorf("expected adverse effect in output, got: %s", text)
	}
}

func TestFormatCombinationCondition_WrongType(t *testing.T) {
	node := &Node{
		ID:   "n1",
		Type: NodeTypeDrugCondition,
	}
	if got := FormatCombinationCondition(node); got != "" {
		t.Errorf("expected empty for non-combination node, got: %s", got)
	}
}

func TestGenerateAlternativesText(t *testing.T) {
	req := &ExplainRequest{
		DrugCode:      "N02BA01",
		DiagnosisCode: "E11",
		PatientAge:    55,
		PatientGender: "M",
	}
	text := GenerateAlternativesText(req, "")
	if text != "无可用替代方案" {
		t.Errorf("expected '无可用替代方案' for empty rule ID, got: %s", text)
	}

	// Register a real rule so alternatives include drug/diagnosis codes
	g := NewGraph()
	g.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "N02BA01"}})
	RegisterRuleGraph("alt-rule-001", g)

	text = GenerateAlternativesText(req, "alt-rule-001")
	if !containsStr(text, "N02BA01") {
		t.Errorf("expected drug code in alternatives, got: %s", text)
	}
	if !containsStr(text, "E11") {
		t.Errorf("expected diagnosis code in alternatives, got: %s", text)
	}
}

func TestGenerateAppealMemo(t *testing.T) {
	req := &ExplainRequest{
		DrugCode:      "N02BA01",
		DiagnosisCode: "E11",
		PatientAge:    55,
		PatientGender: "M",
	}
	resp := &ExplainResponse{
		MatchedRuleID: "rule-001",
		RulePath: []RulePathNode{
			{NodeID: "n1", NodeLabel: "阿司匹林限制", NodeType: NodeTypeDrugCondition, ConditionsMet: true},
			{NodeID: "n2", NodeLabel: "糖尿病前提", NodeType: NodeTypeDiagnosisCondition, ConditionsMet: true},
		},
		BlockedReason: "医保限制",
	}
	memo := GenerateAppealMemo(req, resp)
	if memo == "" {
		t.Fatal("GenerateAppealMemo returned empty string")
	}
	if !containsStr(memo, "医保办申诉要点备忘录") {
		t.Errorf("expected memo header, got: %s", memo)
	}
	if !containsStr(memo, "55岁") {
		t.Errorf("expected patient age in memo, got: %s", memo)
	}
	if !containsStr(memo, "rule-001") {
		t.Errorf("expected rule ID in memo, got: %s", memo)
	}
	if !containsStr(memo, "阿司匹林限制") {
		t.Errorf("expected rule path node in memo, got: %s", memo)
	}
}

func TestGenerateReadableText(t *testing.T) {
	path := []RulePathNode{
		{NodeID: "n1", NodeLabel: "阿司匹林限制", NodeType: NodeTypeDrugCondition, ConditionsMet: true},
		{NodeID: "n2", NodeLabel: "糖尿病诊断要求", NodeType: NodeTypeDiagnosisCondition, ConditionsMet: true},
	}
	text := GenerateReadableText(path, "医保限制")
	if text == "" {
		t.Fatal("GenerateReadableText returned empty string")
	}
	if !containsStr(text, "阿司匹林限制") {
		t.Errorf("expected node label in output, got: %s", text)
	}
	if !containsStr(text, "拦截原因") {
		t.Errorf("expected blocked reason in output, got: %s", text)
	}
}

func TestGenerateReadableText_EmptyPath(t *testing.T) {
	text := GenerateReadableText([]RulePathNode{}, "some reason")
	if text != "未匹配到任何规则" {
		t.Errorf("expected '未匹配到任何规则', got: %s", text)
	}
}

func TestDefaultExplainOptions(t *testing.T) {
	opts := DefaultExplainOptions()
	if opts == nil {
		t.Fatal("DefaultExplainOptions returned nil")
	}
	if !opts.IncludeRuleDetails {
		t.Error("expected IncludeRuleDetails to be true by default")
	}
	if opts.OutputFormat != "text" {
		t.Errorf("expected output format 'text', got: %s", opts.OutputFormat)
	}
}

func TestExplain(t *testing.T) {
	g := NewGraph()
	drugNode := &Node{
		ID:    "n1",
		Type:  NodeTypeDrugCondition,
		Label: "阿司匹林限制",
		Conditions: map[string]interface{}{
			"drug_code": "N02BA01-UNIQUE-TEST",
			"drug_name": "阿司匹林",
		},
	}
	g.AddNode(drugNode)
	RegisterRuleGraph("aaa-rule-test-001", g)

	req := &ExplainRequest{
		DrugCode:      "N02BA01-UNIQUE-TEST",
		DiagnosisCode: "E11",
		PatientAge:    55,
		PatientGender: "M",
	}
	patient := &PatientInfo{
		Age:    55,
		Gender: "M",
	}
	resp := Explain(req, patient)
	if resp == nil {
		t.Fatal("Explain returned nil response")
	}
	if resp.MatchedRuleID != "aaa-rule-test-001" {
		t.Errorf("expected rule ID 'aaa-rule-test-001', got: %s", resp.MatchedRuleID)
	}
	if resp.ReadableText == "" {
		t.Error("expected non-empty readable text")
	}
}

func TestValidateRequest_Full(t *testing.T) {
	tests := []struct {
		name    string
		req     *ExplainRequest
		wantErr bool
	}{
		{name: "both empty", req: &ExplainRequest{}, wantErr: true},
		{name: "valid with drug code", req: &ExplainRequest{DrugCode: "N02BA01"}, wantErr: false},
		{name: "valid with diagnosis code", req: &ExplainRequest{DiagnosisCode: "E11"}, wantErr: false},
		{name: "age too high", req: &ExplainRequest{DrugCode: "N02BA01", PatientAge: 200}, wantErr: true},
		{name: "negative age", req: &ExplainRequest{DrugCode: "N02BA01", PatientAge: -1}, wantErr: true},
		{name: "valid with both codes", req: &ExplainRequest{DrugCode: "N02BA01", DiagnosisCode: "E11", PatientAge: 55}, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRequest(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestMultipleRuleMatching(t *testing.T) {
	g1 := NewGraph()
	g1.AddNode(&Node{ID: "n1", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "DMULTI001_X7Z2"}})
	RegisterRuleGraph("multi_rule_1", g1)

	g2 := NewGraph()
	g2.AddNode(&Node{ID: "n2", Type: NodeTypeDrugCondition, Label: "drug", Conditions: map[string]interface{}{"drug_code": "DMULTI001_X7Z2"}})
	RegisterRuleGraph("multi_rule_2", g2)

	matches := FindMatchingRules("DMULTI001_X7Z2", "")
	if len(matches) < 2 {
		t.Errorf("expected at least 2 matches, got %d: %v", len(matches), matches)
	}
}
