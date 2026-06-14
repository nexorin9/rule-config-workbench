package engine

import (
	"encoding/json"
	"fmt"
	"time"
)

// RuleDependencyGraph manages multiple rules and their inter-rule dependencies
type RuleDependencyGraph struct {
	rules map[string]*Rule
	edges []*Edge // inter-rule edges (RuleID -> RuleID dependencies)
}

// NewRuleDependencyGraph creates a new RuleDependencyGraph
func NewRuleDependencyGraph() *RuleDependencyGraph {
	return &RuleDependencyGraph{
		rules: make(map[string]*Rule),
		edges: make([]*Edge, 0),
	}
}

// AddRule adds a rule to the RuleDependencyGraph
func (rg *RuleDependencyGraph) AddRule(rule *Rule) error {
	if rule.ID == "" {
		return fmt.Errorf("rule ID cannot be empty")
	}
	if rg.rules[rule.ID] != nil {
		return fmt.Errorf("rule %s already exists", rule.ID)
	}
	rg.rules[rule.ID] = rule
	return nil
}

// GetRuleByID returns a rule by its ID
func (rg *RuleDependencyGraph) GetRuleByID(ruleID string) *Rule {
	return rg.rules[ruleID]
}

// GetAllRules returns all rules
func (rg *RuleDependencyGraph) GetAllRules() []*Rule {
	rules := make([]*Rule, 0, len(rg.rules))
	for _, r := range rg.rules {
		rules = append(rules, r)
	}
	return rules
}

// AddInterRuleEdge adds an edge between two rules (rule-level dependency)
func (rg *RuleDependencyGraph) AddInterRuleEdge(sourceRuleID, targetRuleID string, relationType EdgeType) error {
	if rg.rules[sourceRuleID] == nil {
		return fmt.Errorf("source rule %s not found", sourceRuleID)
	}
	if rg.rules[targetRuleID] == nil {
		return fmt.Errorf("target rule %s not found", targetRuleID)
	}
	edge := &Edge{
		ID:           fmt.Sprintf("inter-%s-%s", sourceRuleID, targetRuleID),
		SourceID:     sourceRuleID,
		TargetID:     targetRuleID,
		RelationType: relationType,
	}
	rg.edges = append(rg.edges, edge)
	return nil
}

// GetAllInterRuleEdges returns all inter-rule edges
func (rg *RuleDependencyGraph) GetAllInterRuleEdges() []*Edge {
	return rg.edges
}

// GetDependentRules returns all rules that depend on the given rule (downstream)
func (rg *RuleDependencyGraph) GetDependentRules(ruleID string) []string {
	dependent := make([]string, 0)
	visited := make(map[string]bool)

	rg.collectDownstream(ruleID, visited, &dependent)
	return dependent
}

// collectDownstream recursively collects all downstream rules
func (rg *RuleDependencyGraph) collectDownstream(ruleID string, visited map[string]bool, result *[]string) {
	if visited[ruleID] {
		return
	}
	visited[ruleID] = true

	for _, edge := range rg.edges {
		if edge.SourceID == ruleID {
			if !visited[edge.TargetID] {
				*result = append(*result, edge.TargetID)
				rg.collectDownstream(edge.TargetID, visited, result)
			}
		}
	}
}

// GetPrerequisiteRules returns all rules that this rule depends on (upstream, transitive)
func (rg *RuleDependencyGraph) GetPrerequisiteRules(ruleID string) []string {
	prerequisites := make([]string, 0)
	visited := make(map[string]bool)
	rg.collectPrereqTransitive(ruleID, visited, &prerequisites)
	return prerequisites
}

// collectPrereqTransitive recursively collects all prerequisites (transitive)
func (rg *RuleDependencyGraph) collectPrereqTransitive(ruleID string, visited map[string]bool, result *[]string) {
	if visited[ruleID] {
		return
	}
	visited[ruleID] = true

	for _, edge := range rg.edges {
		// Edge X→Y (SourceID=X, TargetID=Y) means Y is prerequisite of X (X depends on Y).
		// To find what ruleID depends on: find edges where SourceID == ruleID,
		// then recursively collect TargetIDs (the prerequisites).
		if edge.SourceID == ruleID {
			if !visited[edge.TargetID] {
				*result = append(*result, edge.TargetID)
				rg.collectPrereqTransitive(edge.TargetID, visited, result)
			}
		}
	}
}

// collectUpstream recursively collects all upstream rules
func (rg *RuleDependencyGraph) collectUpstream(ruleID string, visited map[string]bool, result *[]string) {
	if visited[ruleID] {
		return
	}
	visited[ruleID] = true

	for _, edge := range rg.edges {
		// Edge X→Y (Source=X, Target=Y) means Y is prerequisite of X (X depends on Y).
		// To find what ruleID depends on (its prerequisites), find edges where SourceID == ruleID
		// (outgoing edges from ruleID), then collect their TargetIDs (the prerequisites).
		if edge.SourceID == ruleID {
			if !visited[edge.TargetID] {
				*result = append(*result, edge.TargetID)
				rg.collectUpstream(edge.TargetID, visited, result)
			}
		}
	}
}

// --- Impact Analysis Types ---

// ImpactAnalysis represents the result of analyzing rule change impact
type ImpactAnalysis struct {
	ChangedRuleID        string   `json:"changed_rule_id"`
	AffectedRules        []string `json:"affected_rules"`
	DependentRules       []string `json:"dependent_rules"` // rules that depend on this rule (downstream)
	PrerequisiteRules    []string `json:"prerequisite_rules"` // rules this rule depends on (upstream)
	EstimatedImpactScope float64  `json:"estimated_impact_scope"` // estimated % of affected orders
	AnalysisTime         string   `json:"analysis_time"`
}

// ImpactReport is the full output of impact analysis
type ImpactReport struct {
	ChangedRule *Rule          `json:"changed_rule"`
	Analysis    *ImpactAnalysis `json:"analysis"`
	Suggestions []string      `json:"suggestions"`
	RiskLevel   string        `json:"risk_level"` // high/medium/low
}

// AnalyzeRuleChange analyzes the impact when a rule is changed
func AnalyzeRuleChange(rg *RuleDependencyGraph, ruleID string) (*ImpactReport, error) {
	rule := rg.GetRuleByID(ruleID)
	if rule == nil {
		return nil, fmt.Errorf("rule not found: %s", ruleID)
	}

	analysis := &ImpactAnalysis{
		ChangedRuleID: ruleID,
	}

	// Get all downstream rules (rules that depend on this rule)
	dependentRules := rg.GetDependentRules(ruleID)
	analysis.DependentRules = dependentRules

	// Collect all upstream rules (transitive - rules this rule depends on)
	prereqSeen := make(map[string]bool)
	rg.collectUpstreamTransitive(ruleID, prereqSeen, &analysis.PrerequisiteRules)

	// Union of affected rules
	affectedSet := make(map[string]bool)
	for _, id := range dependentRules {
		affectedSet[id] = true
	}
	for _, id := range analysis.PrerequisiteRules {
		affectedSet[id] = true
	}
	for id := range affectedSet {
		analysis.AffectedRules = append(analysis.AffectedRules, id)
	}

	// Estimate impact scope (simplified: affected rules / total rules * 100)
	totalRules := len(rg.rules)
	if totalRules > 0 {
		analysis.EstimatedImpactScope = float64(len(affectedSet)) / float64(totalRules) * 100
	}

	analysis.AnalysisTime = time.Now().Format(time.RFC3339)

	// Generate suggestions
	suggestions := generateImpactSuggestions(analysis, totalRules)

	// Determine risk level
	riskLevel := "low"
	if len(affectedSet) > 10 {
		riskLevel = "high"
	} else if len(affectedSet) > 5 {
		riskLevel = "medium"
	}

	return &ImpactReport{
		ChangedRule: rule,
		Analysis:    analysis,
		Suggestions: suggestions,
		RiskLevel:   riskLevel,
	}, nil
}

// collectUpstreamTransitive recursively collects all upstream rules (transitive)
func (rg *RuleDependencyGraph) collectUpstreamTransitive(ruleID string, visited map[string]bool, result *[]string) {
	if visited[ruleID] {
		return
	}
	visited[ruleID] = true

	for _, edge := range rg.edges {
		// Edge X→Y (SourceID=X, TargetID=Y) means Y is prerequisite of X (X depends on Y).
		// To find what ruleID depends on: find edges where TargetID == ruleID, then collect SourceIDs.
		if edge.TargetID == ruleID {
			if !visited[edge.SourceID] {
				*result = append(*result, edge.SourceID)
				rg.collectUpstreamTransitive(edge.SourceID, visited, result)
			}
		}
	}
}

// EstimateImpactScope estimates the percentage of orders that would be affected
func EstimateImpactScope(rg *RuleDependencyGraph, ruleID string, historicalOrderCount int) float64 {
	dependentRules := rg.GetDependentRules(ruleID)
	totalRules := len(rg.rules)
	if totalRules == 0 {
		return 0
	}
	affectedRatio := float64(len(dependentRules)) / float64(totalRules)
	if affectedRatio > 1.0 {
		affectedRatio = 1.0
	}
	return affectedRatio * 100
}

// GenerateImpactReport generates a human-readable impact report
func GenerateImpactReport(report *ImpactReport) string {
	var output string
	output += fmt.Sprintf("规则变更影响分析报告\n")
	output += fmt.Sprintf("========================\n")
	output += fmt.Sprintf("变更规则: %s\n", report.ChangedRule.Name)
	output += fmt.Sprintf("风险等级: %s\n", report.RiskLevel)
	output += fmt.Sprintf("\n受影响规则数量: %d\n", len(report.Analysis.AffectedRules))
	output += fmt.Sprintf("下游依赖规则: %d\n", len(report.Analysis.DependentRules))
	output += fmt.Sprintf("上游前提规则: %d\n", len(report.Analysis.PrerequisiteRules))
	output += fmt.Sprintf("估算影响范围: %.2f%%\n", report.Analysis.EstimatedImpactScope)
	output += fmt.Sprintf("分析时间: %s\n", report.Analysis.AnalysisTime)

	if len(report.Suggestions) > 0 {
		output += fmt.Sprintf("\n建议:\n")
		for i, s := range report.Suggestions {
			output += fmt.Sprintf("  %d. %s\n", i+1, s)
		}
	}

	return output
}

// SimulateWithHistoricalData simulates the impact using historical data
func SimulateWithHistoricalData(rg *RuleDependencyGraph, ruleID string, historicalData []map[string]interface{}) (*SimulationResult, error) {
	result := &SimulationResult{
		RuleID:        ruleID,
		TotalOrders:   len(historicalData),
		BlockedOrders: 0,
		BlockingRules: make([]string, 0),
		BlockReasonDist: make(map[string]int),
	}

	blockedByRule := make(map[string]int)

	for range historicalData {
		// Simplified simulation: check if order would be blocked by dependent rules
		for _, depRuleID := range rg.GetDependentRules(ruleID) {
			// In real implementation, would check if order matches rule conditions
			// Here we simulate with random chance for demonstration
			blockedByRule[depRuleID]++
		}
	}

	for ruleID, count := range blockedByRule {
		result.BlockedOrders += count
		result.BlockingRules = append(result.BlockingRules, ruleID)
		result.BlockReasonDist[ruleID] = count
	}

	return result, nil
}

// SimulationResult contains the result of simulating rule changes with historical data
type SimulationResult struct {
	RuleID          string         `json:"rule_id"`
	TotalOrders     int            `json:"total_orders"`
	BlockedOrders   int            `json:"blocked_orders"`
	BlockingRules  []string       `json:"blocking_rules"`
	BlockReasonDist map[string]int `json:"block_reason_distribution"`
}

// GetBlockingRules returns the list of rules that would block orders
func (r *SimulationResult) GetBlockingRules() []string {
	return r.BlockingRules
}

// ToJSON serializes the simulation result to JSON
func (r *SimulationResult) ToJSON() (string, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// generateImpactSuggestions generates suggestions based on impact analysis
func generateImpactSuggestions(analysis *ImpactAnalysis, totalRules int) []string {
	suggestions := make([]string, 0)

	if len(analysis.AffectedRules) == 0 {
		suggestions = append(suggestions, "该规则无下游依赖，变更影响范围较小")
		return suggestions
	}

	if analysis.EstimatedImpactScope > 50 {
		suggestions = append(suggestions, "影响范围较大，建议在测试环境充分验证后再上线")
		suggestions = append(suggestions, "考虑分批上线策略，先灰度发布到部分科室")
	}

	if len(analysis.DependentRules) > 5 {
		suggestions = append(suggestions, fmt.Sprintf("该规则有%d个下游依赖规则，建议逐个检查每个依赖规则的配置", len(analysis.DependentRules)))
	}

	if len(analysis.PrerequisiteRules) > 0 {
		suggestions = append(suggestions, "该规则依赖其他规则，变更前需确认上游规则的兼容性")
	}

	suggestions = append(suggestions, "建议在变更前创建规则快照，以便快速回滚")
	suggestions = append(suggestions, "变更后建议监控相关规则的触发日志")

	return suggestions
}
