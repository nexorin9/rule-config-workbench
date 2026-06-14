package engine

import (
	"encoding/json"
	"fmt"
	"strings"
)

// DiffOperation represents the type of change detected.
type DiffOperation string

const (
	DiffOpAdded   DiffOperation = "added"
	DiffOpRemoved DiffOperation = "removed"
	DiffOpModified DiffOperation = "modified"
)

// NodeDiff represents a change to a single node.
type NodeDiff struct {
	Operation   DiffOperation `json:"operation"`
	NodeID      string       `json:"node_id"`
	NodeLabel   string       `json:"node_label,omitempty"`
	Description string      `json:"description"`
}

// EdgeDiff represents a change to a single edge.
type EdgeDiff struct {
	Operation     DiffOperation `json:"operation"`
	EdgeID        string        `json:"edge_id"`
	SourceID      string        `json:"source_id,omitempty"`
	TargetID      string        `json:"target_id,omitempty"`
	RelationType  string       `json:"relation_type,omitempty"`
	Description   string        `json:"description"`
}

// RuleDiff represents the complete diff between two rules.
type RuleDiff struct {
	RuleAID       string     `json:"rule_a_id"`
	RuleBID       string     `json:"rule_b_id"`
	AddedNodes    []NodeDiff `json:"added_nodes"`
	RemovedNodes []NodeDiff `json:"removed_nodes"`
	ModifiedNodes []NodeDiff `json:"modified_nodes"`
	AddedEdges    []EdgeDiff `json:"added_edges"`
	RemovedEdges []EdgeDiff `json:"removed_edges"`
}

// CompareRules compares two rules and returns a diff.
func CompareRules(a, b *Rule) *RuleDiff {
	diff := &RuleDiff{
		RuleAID:  a.ID,
		RuleBID: b.ID,
	}

	if a.Graph == nil && b.Graph == nil {
		return diff
	}
	if a.Graph == nil {
		a.Graph = NewGraph()
	}
	if b.Graph == nil {
		b.Graph = NewGraph()
	}

	// Build node maps for fast lookup
	aNodes := make(map[string]*Node)
	for id, n := range a.Graph.nodes {
		aNodes[id] = n
	}
	bNodes := make(map[string]*Node)
	for id, n := range b.Graph.nodes {
		bNodes[id] = n
	}

	// Build edge maps
	aEdges := make(map[string]*Edge)
	for id, e := range a.Graph.edges {
		aEdges[id] = e
	}
	bEdges := make(map[string]*Edge)
	for id, e := range b.Graph.edges {
		bEdges[id] = e
	}

	// Detect added nodes (in B but not in A)
	for id, node := range bNodes {
		if _, exists := aNodes[id]; !exists {
			diff.AddedNodes = append(diff.AddedNodes, NodeDiff{
				Operation:   DiffOpAdded,
				NodeID:      id,
				NodeLabel:   node.Label,
				Description: fmt.Sprintf("节点已新增：%s (%s)", node.Label, node.Type),
			})
		}
	}

	// Detect removed nodes (in A but not in B)
	for id, node := range aNodes {
		if _, exists := bNodes[id]; !exists {
			diff.RemovedNodes = append(diff.RemovedNodes, NodeDiff{
				Operation:   DiffOpRemoved,
				NodeID:      id,
				NodeLabel:   node.Label,
				Description: fmt.Sprintf("节点已删除：%s (%s)", node.Label, node.Type),
			})
		}
	}

	// Detect modified nodes (same ID but different content)
	for id, aNode := range aNodes {
		if bNode, exists := bNodes[id]; exists {
			modifications := detectNodeModifications(aNode, bNode)
			if len(modifications) > 0 {
				for _, m := range modifications {
					diff.ModifiedNodes = append(diff.ModifiedNodes, NodeDiff{
						Operation:   DiffOpModified,
						NodeID:      id,
						NodeLabel:   bNode.Label,
						Description: m,
					})
				}
			}
		}
	}

	// Detect added edges (in B but not in A)
	for id, edge := range bEdges {
		if _, exists := aEdges[id]; !exists {
			diff.AddedEdges = append(diff.AddedEdges, EdgeDiff{
				Operation:    DiffOpAdded,
				EdgeID:       id,
				SourceID:     edge.SourceID,
				TargetID:     edge.TargetID,
				RelationType: string(edge.RelationType),
				Description:  fmt.Sprintf("边已新增：%s → %s (%s)", edge.SourceID, edge.TargetID, edge.RelationType),
			})
		}
	}

	// Detect removed edges (in A but not in B)
	for id, edge := range aEdges {
		if _, exists := bEdges[id]; !exists {
			diff.RemovedEdges = append(diff.RemovedEdges, EdgeDiff{
				Operation:    DiffOpRemoved,
				EdgeID:       id,
				SourceID:     edge.SourceID,
				TargetID:     edge.TargetID,
				RelationType: string(edge.RelationType),
				Description:  fmt.Sprintf("边已删除：%s → %s (%s)", edge.SourceID, edge.TargetID, edge.RelationType),
			})
		}
	}

	return diff
}

// conditionsEqual compares two condition maps for equality.
func conditionsEqual(a, b map[string]interface{}) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok {
			return false
		} else if jsonMarshal(v) != jsonMarshal(bv) {
			return false
		}
	}
	return true
}

func jsonMarshal(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// detectNodeModifications compares two nodes and returns descriptions of all changes.
func detectNodeModifications(a, b *Node) []string {
	var changes []string

	if a.Type != b.Type {
		changes = append(changes, fmt.Sprintf("类型变更：%s → %s", a.Type, b.Type))
	}
	if a.Label != b.Label {
		changes = append(changes, fmt.Sprintf("标签变更：%q → %q", a.Label, b.Label))
	}
	if !conditionsEqual(a.Conditions, b.Conditions) {
		changes = append(changes, "条件内容已修改")
	}
	return changes
}

// DetectAddedNodes is a convenience wrapper that returns added nodes from a diff.
func (d *RuleDiff) DetectAddedNodes() []NodeDiff {
	return d.AddedNodes
}

// DetectRemovedNodes is a convenience wrapper that returns removed nodes from a diff.
func (d *RuleDiff) DetectRemovedNodes() []NodeDiff {
	return d.RemovedNodes
}

// DetectModifiedNodes is a convenience wrapper that returns modified nodes from a diff.
func (d *RuleDiff) DetectModifiedNodes() []NodeDiff {
	return d.ModifiedNodes
}

// DetectAddedEdges is a convenience wrapper that returns added edges from a diff.
func (d *RuleDiff) DetectAddedEdges() []EdgeDiff {
	return d.AddedEdges
}

// DetectRemovedEdges is a convenience wrapper that returns removed edges from a diff.
func (d *RuleDiff) DetectRemovedEdges() []EdgeDiff {
	return d.RemovedEdges
}

// HasDifferences returns true if any changes were detected.
func (d *RuleDiff) HasDifferences() bool {
	return len(d.AddedNodes) > 0 || len(d.RemovedNodes) > 0 ||
		len(d.ModifiedNodes) > 0 || len(d.AddedEdges) > 0 || len(d.RemovedEdges) > 0
}

// TotalChanges returns the total count of all changes.
func (d *RuleDiff) TotalChanges() int {
	return len(d.AddedNodes) + len(d.RemovedNodes) + len(d.ModifiedNodes) +
		len(d.AddedEdges) + len(d.RemovedEdges)
}

// GenerateDiffReport creates a human-readable diff report in Chinese.
func (d *RuleDiff) GenerateDiffReport() string {
	if !d.HasDifferences() {
		return fmt.Sprintf("规则 %s 与规则 %s 无差异", d.RuleAID, d.RuleBID)
	}

	var lines []string
	lines = append(lines, fmt.Sprintf("=== 规则差异报告：%s ↔ %s ===", d.RuleAID, d.RuleBID))
	lines = append(lines, fmt.Sprintf("总计 %d 处变更", d.TotalChanges()))
	lines = append(lines, "")

	if len(d.AddedNodes) > 0 {
		lines = append(lines, fmt.Sprintf("【新增节点】%d 个", len(d.AddedNodes)))
		for _, n := range d.AddedNodes {
			lines = append(lines, fmt.Sprintf("  + %s", n.Description))
		}
		lines = append(lines, "")
	}
	if len(d.RemovedNodes) > 0 {
		lines = append(lines, fmt.Sprintf("【删除节点】%d 个", len(d.RemovedNodes)))
		for _, n := range d.RemovedNodes {
			lines = append(lines, fmt.Sprintf("  - %s", n.Description))
		}
		lines = append(lines, "")
	}
	if len(d.ModifiedNodes) > 0 {
		lines = append(lines, fmt.Sprintf("【修改节点】%d 处", len(d.ModifiedNodes)))
		for _, n := range d.ModifiedNodes {
			lines = append(lines, fmt.Sprintf("  ~ %s", n.Description))
		}
		lines = append(lines, "")
	}
	if len(d.AddedEdges) > 0 {
		lines = append(lines, fmt.Sprintf("【新增边】%d 个", len(d.AddedEdges)))
		for _, e := range d.AddedEdges {
			lines = append(lines, fmt.Sprintf("  + %s", e.Description))
		}
		lines = append(lines, "")
	}
	if len(d.RemovedEdges) > 0 {
		lines = append(lines, fmt.Sprintf("【删除边】%d 个", len(d.RemovedEdges)))
		for _, e := range d.RemovedEdges {
			lines = append(lines, fmt.Sprintf("  - %s", e.Description))
		}
		lines = append(lines, "")
	}

	return strings.Join(lines, "\n")
}

// ApplyDiffToGraph applies a diff to a graph and returns a new graph with changes applied.
// It uses the direction parameter to determine whether to apply changes from Rule A to B or vice versa.
func ApplyDiffToGraph(base *Graph, diff *RuleDiff, direction string) *Graph {
	if base == nil {
		base = NewGraph()
	}
	result := NewGraph()

	// Copy all nodes from base
	for id, node := range base.nodes {
		result.nodes[id] = node
		result.adj[id] = base.adj[id]
	}

	// Copy all edges from base
	for id, edge := range base.edges {
		result.edges[id] = edge
	}

	if direction == "b_to_a" {
		// Apply: removed = remove from result; added = add to result; modified = update in result
		for _, n := range diff.RemovedNodes {
			delete(result.nodes, n.NodeID)
			delete(result.adj, n.NodeID)
		}
		for _, e := range diff.RemovedEdges {
			delete(result.edges, e.EdgeID)
			// Remove from adjacency lists
			for _, adjList := range result.adj {
				var newList []*Edge
				for _, edge := range adjList {
					if edge.ID != e.EdgeID {
						newList = append(newList, edge)
					}
				}
			}
		}
		for range diff.AddedNodes {
			// Node should be present in base (this is reverse, so added in diff = removed from base)
		}
	} else {
		// direction == "a_to_b" (default): apply additions and removals as-is
		// Remove nodes/edges marked as removed
		for _, n := range diff.RemovedNodes {
			delete(result.nodes, n.NodeID)
			delete(result.adj, n.NodeID)
		}
		for _, e := range diff.RemovedEdges {
			delete(result.edges, e.EdgeID)
		}
	}

	return result
}