package engine

import (
	"fmt"
	"sort"
)

// ConfidenceScore represents a confidence score for a rule match
type ConfidenceScore struct {
	RuleID              string   `json:"rule_id"`
	RuleName            string   `json:"rule_name"`
	NodeMatchScore      float64  `json:"node_match_score"`
	EdgeMatchScore      float64  `json:"edge_match_score"`
	OverallScore        float64  `json:"overall_score"`
	MatchDetails        string   `json:"match_details"`
	Rank                int      `json:"rank"`
	ContributingFactors []string `json:"contributing_factors"`
}

// ScoringInput holds the input data for scoring a rule against a query
type ScoringInput struct {
	QueryDrugCode      string
	QueryDiagnosisCode string
	QueryPatientAge    int
	QueryPatientGender string
	Rule               *Rule
}

// NodeMatchResult holds details of how a single node matched
type NodeMatchResult struct {
	NodeID    string   `json:"node_id"`
	NodeLabel string   `json:"node_label"`
	NodeType  NodeType `json:"node_type"`
	Score     float64  `json:"score"`
	Matched   bool     `json:"matched"`
	Reason    string   `json:"reason"`
}

// EdgeMatchResult holds details of how a single edge matched
type EdgeMatchResult struct {
	EdgeID        string   `json:"edge_id"`
	SourceID      string   `json:"source_id"`
	TargetID      string   `json:"target_id"`
	RelationType  EdgeType `json:"relation_type"`
	Score         float64  `json:"score"`
	Matched       bool     `json:"matched"`
	SourceMatched bool     `json:"source_matched"`
	TargetMatched bool     `json:"target_matched"`
}

// ComputeNodeMatchScore calculates how well a rule's nodes match the query
func ComputeNodeMatchScore(input *ScoringInput) (float64, []NodeMatchResult) {
	if input == nil || input.Rule == nil || input.Rule.Graph == nil {
		return 0, nil
	}

	graphNodes := input.Rule.Graph.GetAllNodes()
	results := make([]NodeMatchResult, 0, len(graphNodes))
	var totalScore float64
	var matchedCount int

	for _, node := range graphNodes {
		result := NodeMatchResult{
			NodeID:    node.ID,
			NodeLabel: node.Label,
			NodeType:  node.Type,
			Matched:   false,
			Score:     0,
		}

		switch node.Type {
		case NodeTypeDrugCondition:
			if drugCode, ok := node.Conditions["drug_code"]; ok {
				if fmt.Sprintf("%v", drugCode) == input.QueryDrugCode {
					result.Score = 1.0
					result.Matched = true
					result.Reason = "drug code exact match"
				} else if containsPartialMatch(fmt.Sprintf("%v", drugCode), input.QueryDrugCode) {
					result.Score = 0.6
					result.Matched = true
					result.Reason = "drug code partial match"
				}
			}
			if drugName, ok := node.Conditions["drug_name"]; ok {
				if containsPartialMatch(fmt.Sprintf("%v", drugName), input.QueryDrugCode) {
					result.Score = max(result.Score, 0.5)
					result.Matched = true
					result.Reason = "drug name partial match"
				}
			}

		case NodeTypeDiagnosisCondition:
			if diagCode, ok := node.Conditions["diagnosis_code"]; ok {
				if fmt.Sprintf("%v", diagCode) == input.QueryDiagnosisCode {
					result.Score = 1.0
					result.Matched = true
					result.Reason = "diagnosis code exact match"
				} else if containsPartialMatch(fmt.Sprintf("%v", diagCode), input.QueryDiagnosisCode) {
					result.Score = 0.6
					result.Matched = true
					result.Reason = "diagnosis code partial match"
				}
			}

		case NodeTypeAgeCondition:
			if minAge, ok := node.Conditions["min_age"]; ok {
				if input.QueryPatientAge >= toInt(minAge) {
					result.Score = 1.0
					result.Matched = true
					result.Reason = fmt.Sprintf("patient age %d meets minimum %v", input.QueryPatientAge, minAge)
				}
			}
			if maxAge, ok := node.Conditions["max_age"]; ok {
				if input.QueryPatientAge <= toInt(maxAge) {
					result.Score = max(result.Score, 1.0)
					result.Matched = true
					result.Reason = fmt.Sprintf("patient age %d within maximum %v", input.QueryPatientAge, maxAge)
				}
			}

		case NodeTypeGenderCondition:
			if gender, ok := node.Conditions["gender"]; ok {
				if fmt.Sprintf("%v", gender) == input.QueryPatientGender {
					result.Score = 1.0
					result.Matched = true
					result.Reason = "gender match"
				}
			}

		case NodeTypeCombination:
			condScore := 0.0
			condCount := 0
			for range node.Conditions {
				condScore += 0.5
				condCount++
			}
			if condCount > 0 {
				result.Score = condScore / float64(condCount)
				result.Matched = result.Score > 0
				result.Reason = "combination node evaluated"
			}
		}

		results = append(results, result)
		if result.Matched {
			matchedCount++
			totalScore += result.Score
		}
	}

	if len(graphNodes) > 0 {
		totalScore = totalScore / float64(len(graphNodes))
	}

	return totalScore, results
}

// ComputeEdgeMatchScore calculates how well a rule's edges support the match
func ComputeEdgeMatchScore(input *ScoringInput, nodeResults []NodeMatchResult) (float64, []EdgeMatchResult) {
	if input == nil || input.Rule == nil || input.Rule.Graph == nil {
		return 0, nil
	}

	graphEdges := input.Rule.Graph.GetAllEdges()
	nodeMatched := make(map[string]bool)
	for _, nr := range nodeResults {
		nodeMatched[nr.NodeID] = nr.Matched
	}

	var totalScore float64
	results := make([]EdgeMatchResult, 0, len(graphEdges))

	for _, edge := range graphEdges {
		result := EdgeMatchResult{
			EdgeID:       edge.ID,
			SourceID:    edge.SourceID,
			TargetID:    edge.TargetID,
			RelationType: edge.RelationType,
			Matched:     false,
			Score:       0,
		}

		srcMatched := nodeMatched[edge.SourceID]
		tgtMatched := nodeMatched[edge.TargetID]
		result.SourceMatched = srcMatched
		result.TargetMatched = tgtMatched

		if srcMatched && tgtMatched {
			result.Matched = true
			switch edge.RelationType {
			case EdgeTypeRequires:
				result.Score = 1.2
			case EdgeTypeConflicts:
				result.Score = 1.0
			case EdgeTypeImplies:
				result.Score = 0.8
			case EdgeTypeDependsOn:
				result.Score = 0.7
			}
		} else if srcMatched || tgtMatched {
			result.Score = 0.3
			result.Matched = false
		}

		results = append(results, result)
		totalScore += result.Score
	}

	if len(graphEdges) > 0 {
		totalScore = totalScore / float64(len(graphEdges))
	}

	return totalScore, results
}

// ComputeOverallConfidence computes the combined confidence score
func ComputeOverallConfidence(nodeScore, edgeScore float64) float64 {
	nodeWeight := 0.7
	edgeWeight := 0.3

	overall := (nodeScore * nodeWeight) + (edgeScore * edgeWeight)
	if overall > 1.0 {
		overall = 1.0
	}
	if overall < 0.0 {
		overall = 0.0
	}
	return overall
}

// RankRulesByConfidence sorts rules by their confidence scores in descending order
func RankRulesByConfidence(inputs []*ScoringInput) []*ConfidenceScore {
	if inputs == nil {
		return nil
	}
	scores := make([]*ConfidenceScore, 0, len(inputs))

	for _, input := range inputs {
		if input == nil || input.Rule == nil {
			continue
		}

		nodeScore, nodeResults := ComputeNodeMatchScore(input)
		edgeScore, _ := ComputeEdgeMatchScore(input, nodeResults)
		overall := ComputeOverallConfidence(nodeScore, edgeScore)

		cs := &ConfidenceScore{
			RuleID:         input.Rule.ID,
			RuleName:       input.Rule.Name,
			NodeMatchScore: nodeScore,
			EdgeMatchScore: edgeScore,
			OverallScore:   overall,
			MatchDetails:   fmt.Sprintf("node=%.2f edge=%.2f", nodeScore, edgeScore),
		}
		scores = append(scores, cs)
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].OverallScore > scores[j].OverallScore
	})

	for i, cs := range scores {
		cs.Rank = i + 1
	}

	return scores
}

// GetTopKRules returns the top K rules with highest confidence
func GetTopKRules(scores []*ConfidenceScore, k int) []*ConfidenceScore {
	if k <= 0 {
		k = 10
	}
	if k > len(scores) {
		k = len(scores)
	}
	return scores[:k]
}

// GenerateConfidenceExplanation creates a human-readable explanation of the confidence score
func GenerateConfidenceExplanation(cs *ConfidenceScore) string {
	if cs == nil {
		return ""
	}

	explanation := fmt.Sprintf("规则「%s」置信度评分：%.2f\n\n", cs.RuleName, cs.OverallScore)
	explanation += fmt.Sprintf("节点匹配得分：%.2f\n", cs.NodeMatchScore)
	explanation += fmt.Sprintf("边结构匹配得分：%.2f\n\n", cs.EdgeMatchScore)

	if len(cs.ContributingFactors) > 0 {
		explanation += "主要贡献因素：\n"
		for _, factor := range cs.ContributingFactors {
			explanation += fmt.Sprintf("  • %s\n", factor)
		}
	}

	explanation += fmt.Sprintf("\n综合排名：第 %d 位\n", cs.Rank)
	explanation += fmt.Sprintf("详细信息：%s", cs.MatchDetails)

	return explanation
}

// AddContributingFactor adds a factor to the confidence score explanation
func (cs *ConfidenceScore) AddContributingFactor(factor string) {
	cs.ContributingFactors = append(cs.ContributingFactors, factor)
}

// --- Helper functions ---

func containsPartialMatch(pattern, query string) bool {
	if len(query) == 0 || len(pattern) == 0 {
		return false
	}
	// Check if query is contained in pattern (query is substring of pattern)
	return containsSubstr(pattern, query)
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func toInt(v interface{}) int {
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	case string:
		var result int
		fmt.Sscanf(val, "%d", &result)
		return result
	default:
		return 0
	}
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}