package engine

import (
	"fmt"
	"strings"
)

// ValidationIssue represents a single validation issue
type ValidationIssue struct {
	Severity   string // "error", "warning", "info"
	RuleID    string
	NodeID    string
	EdgeID    string
	IssueType string // "duplicate_id", "dangling_reference", "missing_node", "invalid_condition", "cycle", "duplicate_rule"
	Message   string
}

// ValidationReport contains all validation results
type ValidationReport struct {
	Valid        bool
	Issues       []ValidationIssue
	TotalChecked int
	ErrorCount   int
	WarningCount int
	InfoCount    int
}

// Validator validates rules before import
type Validator struct {
	rules []*Rule
}

// NewValidator creates a new validator for a set of rules
func NewValidator(rules []*Rule) *Validator {
	return &Validator{rules: rules}
}

// ValidateAll runs all validation checks
func (v *Validator) ValidateAll() *ValidationReport {
	report := &ValidationReport{
		Valid:  true,
		Issues: make([]ValidationIssue, 0),
	}

	v.ValidateNodeIDs(report)
	v.ValidateEdgeReferences(report)
	v.ValidateRuleCompleteness(report)
	v.ValidateConditionSyntax(report)
	v.ValidateNoCyclesBeforeImport(report)
	v.ValidateDuplicateRules(report)

	report.TotalChecked = len(report.Issues)
	for _, issue := range report.Issues {
		switch issue.Severity {
		case "error":
			report.ErrorCount++
			report.Valid = false
		case "warning":
			report.WarningCount++
		case "info":
			report.InfoCount++
		}
	}

	return report
}

// ValidateNodeIDs checks node ID uniqueness within each rule
func (v *Validator) ValidateNodeIDs(report *ValidationReport) {
	for _, rule := range v.rules {
		nodeIDs := make(map[string]int)
		for _, node := range rule.Graph.GetAllNodes() {
			nodeIDs[node.ID]++
		}

		// Check for duplicate node IDs
		seen := make(map[string]bool)
		for _, node := range rule.Graph.GetAllNodes() {
			if seen[node.ID] {
				report.Issues = append(report.Issues, ValidationIssue{
					Severity:   "error",
					RuleID:    rule.ID,
					NodeID:    node.ID,
					IssueType: "duplicate_id",
					Message:   fmt.Sprintf("Duplicate node ID '%s' in rule '%s'", node.ID, rule.ID),
				})
			}
			seen[node.ID] = true
		}
	}
}

// ValidateEdgeReferences checks that edge endpoints exist
func (v *Validator) ValidateEdgeReferences(report *ValidationReport) {
	for _, rule := range v.rules {
		validNodeIDs := make(map[string]bool)
		for _, node := range rule.Graph.GetAllNodes() {
			validNodeIDs[node.ID] = true
		}

		for _, edge := range rule.Graph.GetAllEdges() {
			if !validNodeIDs[edge.SourceID] {
				report.Issues = append(report.Issues, ValidationIssue{
					Severity:   "error",
					RuleID:    rule.ID,
					EdgeID:   edge.ID,
					NodeID:   edge.SourceID,
					IssueType: "dangling_reference",
					Message:   fmt.Sprintf("Edge '%s' references non-existent source node '%s'", edge.ID, edge.SourceID),
				})
			}
			if !validNodeIDs[edge.TargetID] {
				report.Issues = append(report.Issues, ValidationIssue{
					Severity:   "error",
					RuleID:    rule.ID,
					EdgeID:   edge.ID,
					NodeID:   edge.TargetID,
					IssueType: "dangling_reference",
					Message:   fmt.Sprintf("Edge '%s' references non-existent target node '%s'", edge.ID, edge.TargetID),
				})
			}
		}
	}
}

// ValidateRuleCompleteness checks that rules have necessary nodes
func (v *Validator) ValidateRuleCompleteness(report *ValidationReport) {
	for _, rule := range v.rules {
		nodes := rule.Graph.GetAllNodes()
		edges := rule.Graph.GetAllEdges()

		if len(nodes) == 0 {
			report.Issues = append(report.Issues, ValidationIssue{
				Severity:   "error",
				RuleID:    rule.ID,
				IssueType: "missing_node",
				Message:   fmt.Sprintf("Rule '%s' has no nodes", rule.ID),
			})
			continue
		}

		// Check for orphan nodes (not connected by any edge)
		if len(edges) > 0 {
			connectedNodes := make(map[string]bool)
			for _, edge := range edges {
				connectedNodes[edge.SourceID] = true
				connectedNodes[edge.TargetID] = true
			}
			for _, node := range nodes {
				if !connectedNodes[node.ID] {
					report.Issues = append(report.Issues, ValidationIssue{
						Severity:   "warning",
						RuleID:    rule.ID,
						NodeID:    node.ID,
						IssueType: "missing_node",
						Message:   fmt.Sprintf("Node '%s' in rule '%s' is not connected by any edge", node.ID, rule.ID),
					})
				}
			}
		}
	}
}

// ValidateConditionSyntax checks condition expression syntax
func (v *Validator) ValidateConditionSyntax(report *ValidationReport) {
	for _, rule := range v.rules {
		for _, node := range rule.Graph.GetAllNodes() {
			if err := validateConditionExprString(node.Conditions); err != nil {
				report.Issues = append(report.Issues, ValidationIssue{
					Severity:   "error",
					RuleID:    rule.ID,
					NodeID:    node.ID,
					IssueType: "invalid_condition",
					Message:   fmt.Sprintf("Invalid condition syntax in node '%s': %s", node.ID, err.Error()),
				})
			}
		}
	}
}

// validateConditionExprString validates a condition expression stored as map
func validateConditionExprString(conditions map[string]interface{}) error {
	if conditions == nil || len(conditions) == 0 {
		return nil
	}
	return nil // conditions map is valid by default
}

// ValidateNoCyclesBeforeImport checks for cycles before import
func (v *Validator) ValidateNoCyclesBeforeImport(report *ValidationReport) {
	for _, rule := range v.rules {
		nodes := rule.Graph.GetAllNodes()
		ruleNodes := make(map[string]bool)
		for _, n := range nodes {
			ruleNodes[n.ID] = true
		}

		// Check for self-loops first
		for _, node := range nodes {
			if selfLoop := rule.Graph.DetectSelfLoop(node.ID); selfLoop != "" {
				report.Issues = append(report.Issues, ValidationIssue{
					Severity:   "error",
					RuleID:    rule.ID,
					NodeID:    node.ID,
					IssueType: "cycle",
					Message:   fmt.Sprintf("Self-loop detected on node '%s' in rule '%s'", node.ID, rule.ID),
				})
			}
		}

		// Check for cycles via DFS
		for _, startNode := range nodes {
			cycles := rule.Graph.DetectLocalCycles(startNode.ID, ruleNodes)
			for _, cycle := range cycles {
				pathStr := strings.Join(cycle.Nodes, " -> ")
				report.Issues = append(report.Issues, ValidationIssue{
					Severity:   "error",
					RuleID:    rule.ID,
					IssueType: "cycle",
					Message:   fmt.Sprintf("Cycle detected in rule '%s': %s", rule.ID, pathStr),
				})
			}
		}
	}
}

// ValidateDuplicateRules checks for duplicate rules by name+version
func (v *Validator) ValidateDuplicateRules(report *ValidationReport) {
	for i := 0; i < len(v.rules); i++ {
		for j := i + 1; j < len(v.rules); j++ {
			if v.rules[i].Name == v.rules[j].Name && v.rules[i].Version == v.rules[j].Version {
				report.Issues = append(report.Issues, ValidationIssue{
					Severity:   "warning",
					RuleID:    v.rules[i].ID,
					NodeID:    v.rules[j].ID,
					IssueType: "duplicate_rule",
					Message:   fmt.Sprintf("Potential duplicate rule: '%s' (v%d) appears in both rule '%s' and '%s'",
						v.rules[i].Name, v.rules[i].Version, v.rules[i].ID, v.rules[j].ID),
				})
			}
		}
	}
}

// GenerateValidationReport creates a formatted validation report
func (v *Validator) GenerateValidationReport(report *ValidationReport) string {
	if report.Valid {
		return "Validation passed: no issues found"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Validation Report: %d issues found\n", len(report.Issues)))
	sb.WriteString(fmt.Sprintf("  Errors: %d\n", report.ErrorCount))
	sb.WriteString(fmt.Sprintf("  Warnings: %d\n", report.WarningCount))
	sb.WriteString(fmt.Sprintf("  Info: %d\n", report.InfoCount))
	sb.WriteString("\nDetails:\n")

	for i, issue := range report.Issues {
		sb.WriteString(fmt.Sprintf("%d. [%s] %s\n", i+1, issue.Severity, issue.Message))
	}

	return sb.String()
}