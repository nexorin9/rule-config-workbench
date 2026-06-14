package engine

import (
	"fmt"
	"strings"
)

type ExplainRequest struct {
	DrugCode      string `json:"drug_code"`
	DiagnosisCode string `json:"diagnosis_code"`
	PatientAge    int    `json:"patient_age"`
	PatientGender string `json:"patient_gender"`
	ProvinceCode  string `json:"province_code"`
}

type ExplainResponse struct {
	ReadableText   string         `json:"readable_text"`
	MatchedRuleID  string         `json:"matched_rule_id"`
	RulePath       []RulePathNode  `json:"rule_path"`
	ConfidenceScore float64       `json:"confidence_score"`
	BlockedReason  string         `json:"blocked_reason"`
}

type PatientInfo struct {
	Age          int      `json:"age"`
	Gender       string   `json:"gender"`
	Allergies    []string `json:"allergies"`
	Complications []string `json:"complications"`
}

type RulePathNode struct {
	NodeID        string                 `json:"node_id"`
	NodeLabel     string                 `json:"node_label"`
	NodeType      NodeType               `json:"node_type"`
	ConditionsMet bool                   `json:"conditions_met"`
}

type ExplainOptions struct {
	IncludeRuleDetails bool   `json:"include_rule_details"`
	IncludeAlternatives bool `json:"include_alternatives"`
	OutputFormat       string `json:"output_format"`
}

type RuleGraph struct {
	RuleID   string  `json:"rule_id"`
	Graph    *Graph  `json:"graph"`
}

var globalRuleGraphs = make(map[string]*Graph)

func GlobalRuleGraphs() map[string]*Graph {
	return globalRuleGraphs
}

func RegisterRuleGraph(ruleID string, g *Graph) {
	globalRuleGraphs[ruleID] = g
}

func FindMatchingRules(drugCode, diagnosisCode string) []string {
	var matched []string
	for ruleID, g := range globalRuleGraphs {
		for _, n := range g.GetAllNodes() {
			if n.Type == NodeTypeDrugCondition {
				if code, ok := n.Conditions["drug_code"].(string); ok && code == drugCode {
					matched = append(matched, ruleID)
					break
				}
			}
			if n.Type == NodeTypeDiagnosisCondition {
				if code, ok := n.Conditions["diagnosis_code"].(string); ok && code == diagnosisCode {
					matched = append(matched, ruleID)
					break
				}
			}
		}
	}
	return matched
}

func MatchConditions(node *Node, patient *PatientInfo) bool {
	for key, val := range node.Conditions {
		switch key {
		case "min_age":
			if age, ok := val.(float64); ok && float64(patient.Age) < age {
				return false
			}
		case "max_age":
			if age, ok := val.(float64); ok && float64(patient.Age) > age {
				return false
			}
		case "gender":
			if gender, ok := val.(string); ok && gender != patient.Gender {
				return false
			}
		}
	}
	return true
}

func BackwardReasoning(graph *Graph, triggerNodeID string, patient *PatientInfo) []RulePathNode {
	var path []RulePathNode

	var collectAncestors func(nodeID string, visited map[string]bool)
	collectAncestors = func(nodeID string, visited map[string]bool) {
		if visited[nodeID] {
			return
		}
		visited[nodeID] = true

		node, err := graph.GetNodeByID(nodeID)
		if err != nil {
			return
		}
		path = append(path, RulePathNode{
			NodeID:        node.ID,
			NodeLabel:     node.Label,
			NodeType:      node.Type,
			ConditionsMet: MatchConditions(node, patient),
		})

		// Traverse INCOMING edges to collect upstream prerequisites
		for _, e := range graph.GetIncomingEdges(nodeID) {
			collectAncestors(e.SourceID, visited)
		}
	}

	visited := make(map[string]bool)
	collectAncestors(triggerNodeID, visited)
	return path
}

func GenerateReadableText(path []RulePathNode, blockedReason string) string {
	if len(path) == 0 {
		return "未匹配到任何规则"
	}

	var parts []string
	parts = append(parts, fmt.Sprintf("根据以下规则，该医嘱被拦截：\n"))

	for i, node := range path {
		status := "满足"
		if !node.ConditionsMet {
			status = "不满足"
		}
		parts = append(parts, fmt.Sprintf("%d. [%s] %s（%s）", i+1, node.NodeType, node.NodeLabel, status))
	}

	if blockedReason != "" {
		parts = append(parts, fmt.Sprintf("\n拦截原因：%s", blockedReason))
	}

	return strings.Join(parts, "\n")
}

func FormatDrugRestriction(node *Node) string {
	if node.Type != NodeTypeDrugCondition {
		return ""
	}
	parts := []string{"药品限制："}
	if code, ok := node.Conditions["drug_code"].(string); ok {
		parts = append(parts, fmt.Sprintf("药品编码 %s", code))
	}
	if name, ok := node.Conditions["drug_name"].(string); ok {
		parts = append(parts, fmt.Sprintf("药品名称 %s", name))
	}
	if indication, ok := node.Conditions["indication"].(string); ok && indication != "" {
		parts = append(parts, fmt.Sprintf("适应症：%s", indication))
	}
	if restriction, ok := node.Conditions["restriction"].(string); ok && restriction != "" {
		parts = append(parts, fmt.Sprintf("限制条件：%s", restriction))
	}
	return strings.Join(parts, " ")
}

func FormatDiagnosisRequirement(node *Node) string {
	if node.Type != NodeTypeDiagnosisCondition {
		return ""
	}
	parts := []string{"诊断要求："}
	if code, ok := node.Conditions["diagnosis_code"].(string); ok {
		parts = append(parts, fmt.Sprintf("诊断编码 %s", code))
	}
	if name, ok := node.Conditions["diagnosis_name"].(string); ok {
		parts = append(parts, fmt.Sprintf("诊断名称 %s", name))
	}
	if level, ok := node.Conditions["severity"].(string); ok && level != "" {
		parts = append(parts, fmt.Sprintf("严重程度：%s", level))
	}
	return strings.Join(parts, " ")
}

func FormatAgeGenderLimit(node *Node) string {
	if node.Type != NodeTypeAgeCondition && node.Type != NodeTypeGenderCondition {
		return ""
	}
	var parts []string
	if node.Type == NodeTypeAgeCondition {
		min, hasMin := node.Conditions["min_age"].(float64)
		max, hasMax := node.Conditions["max_age"].(float64)
		if hasMin && hasMax {
			parts = []string{fmt.Sprintf("年龄限制：%.0f岁至%.0f岁", min, max)}
		} else if hasMin {
			parts = append(parts, fmt.Sprintf("年龄≥%.0f岁", min))
		} else if hasMax {
			parts = append(parts, fmt.Sprintf("年龄≤%.0f岁", max))
		}
	}
	if node.Type == NodeTypeGenderCondition {
		parts = append(parts, "性别限制：")
		if gender, ok := node.Conditions["gender"].(string); ok {
			genderLabel := gender
			if gender == "M" {
				genderLabel = "男性"
			} else if gender == "F" {
				genderLabel = "女性"
			}
			parts = append(parts, fmt.Sprintf("限%s", genderLabel))
		}
	}
	return strings.Join(parts, "")
}

func FormatCombinationCondition(node *Node) string {
	if node.Type != NodeTypeCombination {
		return ""
	}
	parts := []string{"联合用药条件："}
	if drugA, ok := node.Conditions["drug_a"].(string); ok {
		parts = append(parts, fmt.Sprintf("药品A：%s", drugA))
	}
	if drugB, ok := node.Conditions["drug_b"].(string); ok {
		parts = append(parts, fmt.Sprintf("药品B：%s", drugB))
	}
	if relation, ok := node.Conditions["relation"].(string); ok && relation != "" {
		parts = append(parts, fmt.Sprintf("关系：%s", relation))
	}
	if effect, ok := node.Conditions["adverse_effect"].(string); ok && effect != "" {
		parts = append(parts, fmt.Sprintf("不良相互作用：%s", effect))
	}
	return strings.Join(parts, "；")
}

func GenerateAlternativesText(req *ExplainRequest, matchedRuleID string) string {
	if matchedRuleID == "" {
		return "无可用替代方案"
	}
	graph := globalRuleGraphs[matchedRuleID]
	if graph == nil {
		return "规则图谱未找到"
	}
	var alternatives []string
	alternatives = append(alternatives, fmt.Sprintf("针对药品编码 %s 与诊断编码 %s，建议：", req.DrugCode, req.DiagnosisCode))
	alternatives = append(alternatives, "1. 请与主诊医师确认是否有其他可替代药品")
	alternatives = append(alternatives, "2. 如确需使用，请联系医保办申请事前审批")
	alternatives = append(alternatives, "3. 协助准备申诉材料时，请收集患者病历摘要及用药历史")
	return strings.Join(alternatives, "\n")
}

func GenerateAppealMemo(req *ExplainRequest, resp *ExplainResponse) string {
	var sb strings.Builder
	sb.WriteString("【医保办申诉要点备忘录】\n")
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━\n")
	sb.WriteString(fmt.Sprintf("患者信息：%d岁 %s\n", req.PatientAge, formatGender(req.PatientGender)))
	sb.WriteString(fmt.Sprintf("药品编码：%s\n", req.DrugCode))
	sb.WriteString(fmt.Sprintf("诊断编码：%s\n", req.DiagnosisCode))
	sb.WriteString(fmt.Sprintf("匹配规则：%s\n", resp.MatchedRuleID))
	sb.WriteString(fmt.Sprintf("拦截原因：%s\n", resp.BlockedReason))
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━\n")
	sb.WriteString("【申诉要点】\n")
	sb.WriteString("1. 患者是否符合医保限定支付条件（请附病历摘要）\n")
	sb.WriteString("2. 是否存在药品适应症交叉（请附主诊医师说明）\n")
	sb.WriteString("3. 是否有其他治疗方案不可行的说明\n")
	sb.WriteString("【所需材料】\n")
	sb.WriteString("- 患者知情同意书\n")
	sb.WriteString("- 主诊医师填写的特殊情况说明表\n")
	sb.WriteString("- 相关检查报告及病程记录摘要\n")
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━━━\n")
	sb.WriteString(fmt.Sprintf("规则路径：%s\n", formatRulePath(resp.RulePath)))
	return sb.String()
}

func formatGender(gender string) string {
	switch gender {
	case "M":
		return "男性"
	case "F":
		return "女性"
	default:
		return gender
	}
}

func formatRulePath(path []RulePathNode) string {
	if len(path) == 0 {
		return "无"
	}
	var labels []string
	for _, n := range path {
		labels = append(labels, n.NodeLabel)
	}
	return strings.Join(labels, " → ")
}

func Explain(req *ExplainRequest, patient *PatientInfo) *ExplainResponse {
	matchedRules := FindMatchingRules(req.DrugCode, req.DiagnosisCode)
	if len(matchedRules) == 0 {
		return &ExplainResponse{
			ReadableText:   "未找到匹配的规则",
			MatchedRuleID:  "",
			ConfidenceScore: 0,
			BlockedReason:  "no matching rule found",
		}
	}

	ruleID := matchedRules[0]
	graph := globalRuleGraphs[ruleID]

	var triggerNodeID string
	for _, n := range graph.GetAllNodes() {
		if n.Type == NodeTypeDrugCondition {
			if code, ok := n.Conditions["drug_code"].(string); ok && code == req.DrugCode {
				triggerNodeID = n.ID
				break
			}
		}
	}

	path := BackwardReasoning(graph, triggerNodeID, patient)
	readable := GenerateReadableText(path, req.DrugCode+" "+req.DiagnosisCode)

	return &ExplainResponse{
		ReadableText:   readable,
		MatchedRuleID:  ruleID,
		RulePath:       path,
		ConfidenceScore: 0.85,
		BlockedReason:  "医保限制",
	}
}

func ValidateRequest(req *ExplainRequest) error {
	if req.DrugCode == "" && req.DiagnosisCode == "" {
		return fmt.Errorf("drug_code and diagnosis_code cannot both be empty")
	}
	if req.PatientAge < 0 || req.PatientAge > 150 {
		return fmt.Errorf("patient_age out of range")
	}
	return nil
}

func DefaultExplainOptions() *ExplainOptions {
	return &ExplainOptions{
		IncludeRuleDetails: true,
		IncludeAlternatives: false,
		OutputFormat: "text",
	}
}

// CollectAncestorNodes recursively collects all upstream dependency nodes via incoming edges.
// visited prevents infinite loops in cyclic graphs.
func (g *Graph) CollectAncestorNodes(nodeID string, visited map[string]bool) []string {
	if visited[nodeID] {
		return nil
	}
	visited[nodeID] = true

	var ancestors []string
	for _, e := range g.GetIncomingEdges(nodeID) {
		if e.RelationType == EdgeTypeRequires || e.RelationType == EdgeTypeDependsOn {
			ancestors = append(ancestors, e.SourceID)
			ancestors = append(ancestors, g.CollectAncestorNodes(e.SourceID, visited)...)
		}
	}
	return ancestors
}

// FilterApplicableRules filters candidate rules by checking whether all
// prerequisite conditions are satisfied for the given patient.
func FilterApplicableRules(ruleIDs []string, patient *PatientInfo) []string {
	var applicable []string
	for _, ruleID := range ruleIDs {
		g, ok := globalRuleGraphs[ruleID]
		if !ok {
			continue
		}
		allSatisfied := true
		for _, n := range g.GetAllNodes() {
			if n.Type == NodeTypeCombination || n.Type == NodeTypeAgeCondition ||
				n.Type == NodeTypeGenderCondition {
				if !MatchConditions(n, patient) {
					allSatisfied = false
					break
				}
			}
		}
		if allSatisfied {
			applicable = append(applicable, ruleID)
		}
	}
	return applicable
}

// RankRulesByRelevance scores and sorts candidate rules by relevance.
// Higher scores = more relevant. Scoring considers:
// - Number of condition nodes matched (drug + diagnosis)
// - Specificity (number of constraint nodes)
func RankRulesByRelevance(candidates []string, drugCode, diagnosisCode string) []string {
	type scored struct {
		ruleID  string
		score   int
	}

	var scoredCandidates []scored
	for _, ruleID := range candidates {
		g, ok := globalRuleGraphs[ruleID]
		if !ok {
			continue
		}
		score := 0
		for _, n := range g.GetAllNodes() {
			if n.Type == NodeTypeDrugCondition {
				if code, ok := n.Conditions["drug_code"].(string); ok && code == drugCode {
					score += 10
				}
			}
			if n.Type == NodeTypeDiagnosisCondition {
				if code, ok := n.Conditions["diagnosis_code"].(string); ok && code == diagnosisCode {
					score += 10
				}
			}
			if n.Type == NodeTypeAgeCondition || n.Type == NodeTypeGenderCondition ||
				n.Type == NodeTypeCombination {
				score += 5
			}
		}
		scoredCandidates = append(scoredCandidates, scored{ruleID, score})
	}

	// Sort descending by score
	for i := 0; i < len(scoredCandidates); i++ {
		for j := i + 1; j < len(scoredCandidates); j++ {
			if scoredCandidates[j].score > scoredCandidates[i].score {
				scoredCandidates[i], scoredCandidates[j] = scoredCandidates[j], scoredCandidates[i]
			}
		}
	}

	result := make([]string, len(scoredCandidates))
	for i, s := range scoredCandidates {
		result[i] = s.ruleID
	}
	return result
}

// GetTopMatchingRule returns the highest-ranked rule from candidates.
// Returns empty string if no candidates are provided.
func GetTopMatchingRule(candidates []string) string {
	ranked := RankRulesByRelevance(candidates, "", "")
	if len(ranked) == 0 {
		return ""
	}
	return ranked[0]
}