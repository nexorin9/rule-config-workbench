package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// RulePackageMetadata contains metadata about a rule package.
type RulePackageMetadata struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Tags        []string `json:"tags,omitempty"`
}

// RulePackage represents a complete, exportable rule package.
type RulePackage struct {
	Version     string            `json:"version"`
	Metadata    RulePackageMetadata `json:"metadata"`
	Rules       []*Rule           `json:"rules"`
	ExportedAt  time.Time         `json:"exported_at"`
}

// Rule wraps a graph with its name/version for export purposes.
type Rule struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Graph   *Graph  `json:"graph"`
	Version int     `json:"version"`
}

// ExportRulePackage serializes a set of rules into a standard JSON package for HIS consumption.
func ExportRulePackage(rules []*Rule, metadata RulePackageMetadata, version string) (*RulePackage, error) {
	if len(rules) == 0 {
		return nil, errors.New("no rules to export")
	}
	for _, r := range rules {
		if r.Graph == nil {
			return nil, fmt.Errorf("rule %s has nil graph", r.ID)
		}
	}
	pkg := &RulePackage{
		Version:    version,
		Metadata:   metadata,
		Rules:      rules,
		ExportedAt: time.Now().UTC(),
	}
	return pkg, nil
}

// ToJSON serializes the package to a JSON byte slice.
func (p *RulePackage) ToJSON() ([]byte, error) {
	return json.MarshalIndent(p, "", "  ")
}

// FromJSON deserializes a package from JSON bytes.
func FromJSON(data []byte) (*RulePackage, error) {
	var pkg RulePackage
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, fmt.Errorf("failed to parse rule package JSON: %w", err)
	}
	return &pkg, nil
}

// ValidateRulePackage checks structural integrity: node IDs unique, all edge refs valid.
func (p *RulePackage) ValidateRulePackage() error {
	for _, rule := range p.Rules {
		if rule.ID == "" {
			return errors.New("rule has empty ID")
		}
		if rule.Graph == nil {
			return fmt.Errorf("rule %s has nil graph", rule.ID)
		}
		seenNodes := make(map[string]bool)
		for _, n := range rule.Graph.GetAllNodes() {
			if seenNodes[n.ID] {
				return fmt.Errorf("duplicate node ID %s in rule %s", n.ID, rule.ID)
			}
			seenNodes[n.ID] = true
		}
		for _, e := range rule.Graph.GetAllEdges() {
			if !seenNodes[e.SourceID] {
				return fmt.Errorf("edge %s references unknown source node %s in rule %s", e.ID, e.SourceID, rule.ID)
			}
			if !seenNodes[e.TargetID] {
				return fmt.Errorf("edge %s references unknown target node %s in rule %s", e.ID, e.TargetID, rule.ID)
			}
		}
	}
	return nil
}

// ImportRulePackage imports a JSON package and rebuilds the rule graphs.
func ImportRulePackage(data []byte) ([]*Rule, error) {
	pkg, err := FromJSON(data)
	if err != nil {
		return nil, err
	}
	if err := pkg.ValidateRulePackage(); err != nil {
		return nil, fmt.Errorf("invalid rule package: %w", err)
	}
	return pkg.Rules, nil
}

// MergeRulePackages merges two packages. Node IDs in the second package are renumbered
// with a prefix to avoid collisions.
func MergeRulePackages(a, b *RulePackage, mergeTag string) (*RulePackage, error) {
	if mergeTag == "" {
		mergeTag = "merged"
	}
	merged := &RulePackage{
		Version: fmt.Sprintf("%s-merged", a.Version),
		Metadata: RulePackageMetadata{
			Name:        fmt.Sprintf("%s + %s", a.Metadata.Name, b.Metadata.Name),
			Description: fmt.Sprintf("Merged package from %s and %s", a.Metadata.Name, b.Metadata.Name),
			Author:      "system",
			Tags:        append(append([]string{}, a.Metadata.Tags...), b.Metadata.Tags...),
		},
		Rules:      make([]*Rule, 0, len(a.Rules)+len(b.Rules)),
		ExportedAt: time.Now().UTC(),
	}

	idPrefix := fmt.Sprintf("%s_b_", mergeTag)
	bRules := renumberRuleIDs(b.Rules, idPrefix)

	merged.Rules = append(merged.Rules, a.Rules...)
	merged.Rules = append(merged.Rules, bRules...)
	return merged, nil
}

func renumberRuleIDs(rules []*Rule, prefix string) []*Rule {
	result := make([]*Rule, len(rules))
	for i, r := range rules {
		newRule := &Rule{
			ID:      prefix + r.ID,
			Name:    r.Name,
			Version: r.Version,
		}
		if r.Graph != nil {
			g := NewGraph()
			for _, n := range r.Graph.GetAllNodes() {
				newNode := &Node{
					ID:         prefix + n.ID,
					Type:       n.Type,
					Label:      n.Label,
					Conditions: copyMap(n.Conditions),
					Position:   copyPosition(n.Position),
				}
				g.AddNode(newNode)
			}
			for _, e := range r.Graph.GetAllEdges() {
				newEdge := &Edge{
					ID:           prefix + e.ID,
					SourceID:     prefix + e.SourceID,
					TargetID:     prefix + e.TargetID,
					RelationType: e.RelationType,
				}
				g.AddEdge(newEdge)
			}
			newRule.Graph = g
		}
		result[i] = newRule
	}
	return result
}

func copyMap(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return nil
	}
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func copyPosition(p map[string]float64) map[string]float64 {
	if p == nil {
		return nil
	}
	out := make(map[string]float64, len(p))
	for k, v := range p {
		out[k] = v
	}
	return out
}

// DiffRulePackages compares two packages and returns a human-readable diff report.
func DiffRulePackages(a, b *RulePackage) (string, error) {
	diffs := []string{}

	// Index rules by ID
	aMap := make(map[string]*Rule)
	for _, r := range a.Rules {
		aMap[r.ID] = r
	}
	bMap := make(map[string]*Rule)
	for _, r := range b.Rules {
		bMap[r.ID] = r
	}

	// Detect added rules
	for id := range bMap {
		if _, exists := aMap[id]; !exists {
			diffs = append(diffs, fmt.Sprintf("+ Rule added: %s", id))
		}
	}

	// Detect removed rules
	for id := range aMap {
		if _, exists := bMap[id]; !exists {
			diffs = append(diffs, fmt.Sprintf("- Rule removed: %s", id))
		}
	}

	// Detect node/edge count changes
	for id, aRule := range aMap {
		if bRule, exists := bMap[id]; exists {
			aNodes := len(aRule.Graph.GetAllNodes())
			bNodes := len(bRule.Graph.GetAllNodes())
			if bNodes != aNodes {
				diffs = append(diffs, fmt.Sprintf("~ Rule %s: nodes %d -> %d", id, aNodes, bNodes))
			}
			aEdges := len(aRule.Graph.GetAllEdges())
			bEdges := len(bRule.Graph.GetAllEdges())
			if bEdges != aEdges {
				diffs = append(diffs, fmt.Sprintf("~ Rule %s: edges %d -> %d", id, aEdges, bEdges))
			}
		}
	}

	if len(diffs) == 0 && a.Version == b.Version {
		return "No differences found", nil
	}
	header := fmt.Sprintf("Rule Package Diff (%s -> %s):", a.Version, b.Version)
	if len(diffs) == 0 {
		return header, nil
	}
	return fmt.Sprintf("%s\n%s", header, joinLines(diffs)), nil
}

func joinLines(lines []string) string {
	result := ""
	for _, l := range lines {
		result += l + "\n"
	}
	return result
}

// GetRulePackageMetadata returns summary metadata about a package.
func (p *RulePackage) GetRulePackageMetadata() map[string]interface{} {
	totalNodes := 0
	totalEdges := 0
	for _, r := range p.Rules {
		if r.Graph != nil {
			totalNodes += len(r.Graph.GetAllNodes())
			totalEdges += len(r.Graph.GetAllEdges())
		}
	}
	return map[string]interface{}{
		"name":            p.Metadata.Name,
		"version":         p.Version,
		"rule_count":      len(p.Rules),
		"total_nodes":     totalNodes,
		"total_edges":     totalEdges,
		"exported_at":     p.ExportedAt,
		"author":          p.Metadata.Author,
	}
}

// ValidatePackageIntegrity is a thin alias for ValidateRulePackage, for external callers.
func (p *RulePackage) ValidatePackageIntegrity() error {
	return p.ValidateRulePackage()
}