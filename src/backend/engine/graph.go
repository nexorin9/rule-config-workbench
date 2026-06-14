package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type NodeType string

const (
	NodeTypeDrugCondition      NodeType = "drug_condition"
	NodeTypeDiagnosisCondition NodeType = "diagnosis_condition"
	NodeTypeAgeCondition      NodeType = "age_condition"
	NodeTypeGenderCondition   NodeType = "gender_condition"
	NodeTypeCombination       NodeType = "combination"
)

type EdgeType string

const (
	EdgeTypeRequires    EdgeType = "requires"
	EdgeTypeConflicts   EdgeType = "conflicts"
	EdgeTypeImplies     EdgeType = "implies"
	EdgeTypeDependsOn   EdgeType = "depends_on"
)

type Node struct {
	ID         string                 `json:"id"`
	Type       NodeType                `json:"type"`
	Label      string                 `json:"label"`
	Conditions map[string]interface{}  `json:"conditions"`
	Position   map[string]float64      `json:"position,omitempty"`
}

type Edge struct {
	ID         string   `json:"id"`
	SourceID   string   `json:"source_id"`
	TargetID   string   `json:"target_id"`
	RelationType EdgeType `json:"relation_type"`
}

type Graph struct {
	nodes map[string]*Node
	edges map[string]*Edge
	adj   map[string][]*Edge
}

func NewGraph() *Graph {
	return &Graph{
		nodes: make(map[string]*Node),
		edges: make(map[string]*Edge),
		adj:   make(map[string][]*Edge),
	}
}

// MarshalJSON implements json.Marshaler for Graph, using graphDTO.
func (g *Graph) MarshalJSON() ([]byte, error) {
	dto := graphDTO{
		Nodes: g.GetAllNodes(),
		Edges: g.GetAllEdges(),
	}
	return json.Marshal(dto)
}

// UnmarshalJSON implements json.Unmarshaler for Graph.
func (g *Graph) UnmarshalJSON(data []byte) error {
	var dto graphDTO
	if err := json.Unmarshal(data, &dto); err != nil {
		return fmt.Errorf("unmarshal graph: %w", err)
	}
	// Detect duplicate node IDs before they collapse in the map.
	seenNodeIDs := make(map[string]bool)
	for _, n := range dto.Nodes {
		if seenNodeIDs[n.ID] {
			return fmt.Errorf("duplicate node ID %s", n.ID)
		}
		seenNodeIDs[n.ID] = true
	}
	// Detect duplicate edge IDs before they collapse.
	seenEdgeIDs := make(map[string]bool)
	for _, e := range dto.Edges {
		if seenEdgeIDs[e.ID] {
			return fmt.Errorf("duplicate edge ID %s", e.ID)
		}
		seenEdgeIDs[e.ID] = true
	}
	g.nodes = make(map[string]*Node)
	g.edges = make(map[string]*Edge)
	g.adj = make(map[string][]*Edge)
	for _, n := range dto.Nodes {
		g.nodes[n.ID] = n
	}
	for _, e := range dto.Edges {
		g.edges[e.ID] = e
		g.adj[e.SourceID] = append(g.adj[e.SourceID], e)
	}
	return nil
}

func (g *Graph) AddNode(node *Node) error {
	if node.ID == "" {
		return errors.New("node id cannot be empty")
	}
	if _, exists := g.nodes[node.ID]; exists {
		return fmt.Errorf("node %s already exists", node.ID)
	}
	g.nodes[node.ID] = node
	return nil
}

func (g *Graph) RemoveNode(nodeID string) error {
	if _, exists := g.nodes[nodeID]; !exists {
		return fmt.Errorf("node %s not found", nodeID)
	}
	delete(g.nodes, nodeID)

	// Collect all edges to delete (any edge touching nodeID)
	var toDelete []*Edge
	for _, e := range g.edges {
		if e.SourceID == nodeID || e.TargetID == nodeID {
			toDelete = append(toDelete, e)
		}
	}
	for _, e := range toDelete {
		delete(g.edges, e.ID)
	}

	// Rebuild adjacency: remove nodeID entry and clean references in all other lists
	delete(g.adj, nodeID)
	for sid := range g.adj {
		var kept []*Edge
		for _, e := range g.adj[sid] {
			if e.SourceID != nodeID && e.TargetID != nodeID {
				kept = append(kept, e)
			}
		}
		g.adj[sid] = kept
	}
	return nil
}

func (g *Graph) UpdateNode(nodeID string, label string, conditions map[string]interface{}) error {
	node, exists := g.nodes[nodeID]
	if !exists {
		return fmt.Errorf("node %s not found", nodeID)
	}
	node.Label = label
	node.Conditions = conditions
	return nil
}

func (g *Graph) AddEdge(edge *Edge) error {
	if _, exists := g.nodes[edge.SourceID]; !exists {
		return fmt.Errorf("source node %s not found", edge.SourceID)
	}
	if _, exists := g.nodes[edge.TargetID]; !exists {
		return fmt.Errorf("target node %s not found", edge.TargetID)
	}
	if edge.ID == "" {
		return errors.New("edge id cannot be empty")
	}
	if _, exists := g.edges[edge.ID]; exists {
		return fmt.Errorf("edge %s already exists", edge.ID)
	}
	g.edges[edge.ID] = edge
	g.adj[edge.SourceID] = append(g.adj[edge.SourceID], edge)
	return nil
}

func (g *Graph) RemoveEdge(edgeID string) error {
	edge, exists := g.edges[edgeID]
	if !exists {
		return fmt.Errorf("edge %s not found", edgeID)
	}
	delete(g.edges, edgeID)
	var kept []*Edge
	for _, e := range g.adj[edge.SourceID] {
		if e.ID != edgeID {
			kept = append(kept, e)
		}
	}
	g.adj[edge.SourceID] = kept
	return nil
}

func (g *Graph) GetNodeByID(id string) (*Node, error) {
	node, exists := g.nodes[id]
	if !exists {
		return nil, fmt.Errorf("node %s not found", id)
	}
	return node, nil
}

func (g *Graph) GetEdgeByID(id string) (*Edge, error) {
	edge, exists := g.edges[id]
	if !exists {
		return nil, fmt.Errorf("edge %s not found", id)
	}
	return edge, nil
}

func (g *Graph) GetNeighbors(nodeID string) []*Edge {
	return g.adj[nodeID]
}

// GetIncomingEdges returns all edges where the given node is the target (incoming edges).
func (g *Graph) GetIncomingEdges(nodeID string) []*Edge {
	var incoming []*Edge
	for _, e := range g.edges {
		if e.TargetID == nodeID {
			incoming = append(incoming, e)
		}
	}
	return incoming
}

func (g *Graph) GetAllNodes() []*Node {
	nodes := make([]*Node, 0, len(g.nodes))
	for _, n := range g.nodes {
		nodes = append(nodes, n)
	}
	return nodes
}

func (g *Graph) GetAllEdges() []*Edge {
	edges := make([]*Edge, 0, len(g.edges))
	for _, e := range g.edges {
		edges = append(edges, e)
	}
	return edges
}

func (g *Graph) NodeCount() int {
	return len(g.nodes)
}

func (g *Graph) EdgeCount() int {
	return len(g.edges)
}

// --- Cycle Detection (Task 9) ---

// DFS color constants for cycle detection
const (
	ColorWhite = 0 // unvisited
	ColorGray  = 1 // in current DFS stack
	ColorBlack = 2 // fully processed
)

// CyclePath holds a detected cycle with its node sequence
type CyclePath struct {
	Nodes []string `json:"nodes"` // ordered node IDs forming the cycle
	RuleA string   `json:"rule_a,omitempty"`
	RuleB string   `json:"rule_b,omitempty"`
}

// DetectSelfLoop checks whether a node has an edge from itself to itself.
// Returns the edge ID if a self-loop exists, empty string otherwise.
func (g *Graph) DetectSelfLoop(nodeID string) string {
	for _, e := range g.adj[nodeID] {
		if e.SourceID == nodeID && e.TargetID == nodeID {
			return e.ID
		}
	}
	return ""
}

// DetectLocalCycles runs DFS from startNodeID within a single rule's subgraph
// and returns all cycles whose nodes are contained within that rule.
// ruleNodes: set of node IDs that belong to this rule (for cross-rule pruning).
func (g *Graph) DetectLocalCycles(startNodeID string, ruleNodes map[string]bool) []CyclePath {
	color := make(map[string]int)
	var cycles []CyclePath

	var dfs func(current string, path []string)
	dfs = func(current string, path []string) {
		color[current] = ColorGray
		path = append(path, current)

		for _, e := range g.adj[current] {
			if !ruleNodes[e.TargetID] {
				continue // skip cross-rule edges
			}
			switch color[e.TargetID] {
			case ColorWhite:
				dfs(e.TargetID, path)
			case ColorGray:
				// Cycle found — extract the loop segment starting from first occurrence
				pos := -1
				for i, nid := range path {
					if nid == e.TargetID {
						pos = i
						break
					}
				}
				cycleNodes := append(path[pos:], e.TargetID)
				cycles = append(cycles, CyclePath{Nodes: cycleNodes})
			}
		}

		color[current] = ColorBlack
	}

	dfs(startNodeID, nil)
	return cycles
}

// DetectCrossRuleCycles traverses edges that cross rule boundaries,
// looking for cycles that span multiple rules via depends_on edges.
func (g *Graph) DetectCrossRuleCycles() []CyclePath {
	color := make(map[string]int)
	var cycles []CyclePath

	var dfs func(current string, path []string)
	dfs = func(current string, path []string) {
		color[current] = ColorGray
		path = append(path, current)

		for _, e := range g.adj[current] {
			// Only follow depends_on edges for cross-rule traversal
			if e.RelationType != EdgeTypeDependsOn {
				continue
			}
			switch color[e.TargetID] {
			case ColorWhite:
				dfs(e.TargetID, path)
			case ColorGray:
				pos := -1
				for i, nid := range path {
					if nid == e.TargetID {
						pos = i
						break
					}
				}
				cycles = append(cycles, CyclePath{Nodes: append(path[pos:], e.TargetID)})
			}
		}

		color[current] = ColorBlack
	}

	for _, nid := range g.nodes {
		if color[nid.ID] == ColorWhite {
			dfs(nid.ID, nil)
		}
	}
	return cycles
}

// DetectAllCycles is the unified entry point: runs self-loop, local, and cross-rule
// detection across all nodes and returns all cycles found.
func (g *Graph) DetectAllCycles() []CyclePath {
	var all []CyclePath

	// Self-loops
	for nid := range g.nodes {
		if edgeID := g.DetectSelfLoop(nid); edgeID != "" {
			all = append(all, CyclePath{
				Nodes: []string{nid, nid},
			})
		}
	}

	// Local cycles across the full graph (all nodes treated as one rule)
	allRuleNodes := make(map[string]bool)
	for nid := range g.nodes {
		allRuleNodes[nid] = true
	}
	color := make(map[string]int)
	var localDFS func(current string, path []string)
	localDFS = func(current string, path []string) {
		color[current] = ColorGray
		path = append(path, current)

		for _, e := range g.adj[current] {
			// Skip self-loops — already captured by DetectSelfLoop
			if e.SourceID == e.TargetID {
				continue
			}
			if !allRuleNodes[e.TargetID] {
				continue
			}
			switch color[e.TargetID] {
			case ColorWhite:
				localDFS(e.TargetID, path)
			case ColorGray:
				pos := -1
				for i, nid := range path {
					if nid == e.TargetID {
						pos = i
						break
					}
				}
				if pos >= 0 {
					all = append(all, CyclePath{Nodes: append(path[pos:], e.TargetID)})
				}
			}
		}
		color[current] = ColorBlack
	}

	for nid := range g.nodes {
		if color[nid] == ColorWhite {
			localDFS(nid, nil)
		}
	}

	// Cross-rule cycles via depends_on edges
	all = append(all, g.DetectCrossRuleCycles()...)
	return all
}

// GetCyclePath returns the full node sequence for a given cycle.
func (g *Graph) GetCyclePath(cycle *CyclePath) []string {
	return cycle.Nodes
}

// --- Serialization / Deserialization (Task 10) ---

// graphDTO is the JSON-serializable representation of a Graph.
type graphDTO struct {
	Nodes []*Node `json:"nodes"`
	Edges []*Edge `json:"edges"`
}

// SerializeToJSON serializes the graph to a JSON string, preserving node positions.
func (g *Graph) SerializeToJSON() (string, error) {
	dto := graphDTO{
		Nodes: g.GetAllNodes(),
		Edges: g.GetAllEdges(),
	}
	data, err := json.Marshal(dto)
	if err != nil {
		return "", fmt.Errorf("serialize to json: %w", err)
	}
	return string(data), nil
}

// DeserializeFromJSON reconstructs a graph from a JSON string.
func DeserializeFromJSON(data string) (*Graph, error) {
	var dto graphDTO
	if err := json.Unmarshal([]byte(data), &dto); err != nil {
		return nil, fmt.Errorf("deserialize from json: %w", err)
	}
	g := NewGraph()
	for _, n := range dto.Nodes {
		if err := g.AddNode(n); err != nil {
			return nil, fmt.Errorf("restore node %s: %w", n.ID, err)
		}
	}
	for _, e := range dto.Edges {
		if err := g.AddEdge(e); err != nil {
			return nil, fmt.Errorf("restore edge %s: %w", e.ID, err)
		}
	}
	return g, nil
}

// SerializeToYAML serializes the graph to a YAML string.
func (g *Graph) SerializeToYAML() (string, error) {
	dto := graphDTO{
		Nodes: g.GetAllNodes(),
		Edges: g.GetAllEdges(),
	}
	data, err := yaml.Marshal(dto)
	if err != nil {
		return "", fmt.Errorf("serialize to yaml: %w", err)
	}
	return string(data), nil
}

// DeserializeFromYAML reconstructs a graph from a YAML string.
func DeserializeFromYAML(data string) (*Graph, error) {
	var dto graphDTO
	if err := yaml.Unmarshal([]byte(data), &dto); err != nil {
		return nil, fmt.Errorf("deserialize from yaml: %w", err)
	}
	g := NewGraph()
	for _, n := range dto.Nodes {
		if err := g.AddNode(n); err != nil {
			return nil, fmt.Errorf("restore node %s: %w", n.ID, err)
		}
	}
	for _, e := range dto.Edges {
		if err := g.AddEdge(e); err != nil {
			return nil, fmt.Errorf("restore edge %s: %w", e.ID, err)
		}
	}
	return g, nil
}

// MergeGraphs merges two graphs, renumbering node and edge IDs to avoid collisions.
// It assigns a prefix to all IDs from graph B so they remain unique.
func MergeGraphs(a, b *Graph, prefix string) (*Graph, error) {
	merged := NewGraph()

	// Copy all nodes and edges from a first
	for _, n := range a.GetAllNodes() {
		if err := merged.AddNode(n); err != nil {
			return nil, fmt.Errorf("merge node from a: %w", err)
		}
	}
	for _, e := range a.GetAllEdges() {
		if err := merged.AddEdge(e); err != nil {
			return nil, fmt.Errorf("merge edge from a: %w", err)
		}
	}

	// Copy all nodes from b with prefixed IDs
	idMap := make(map[string]string) // old node ID -> new node ID
	for _, n := range b.GetAllNodes() {
		newID := prefix + n.ID
		idMap[n.ID] = newID
		newNode := &Node{
			ID:         newID,
			Type:       n.Type,
			Label:      n.Label,
			Conditions: n.Conditions,
			Position:   n.Position,
		}
		if err := merged.AddNode(newNode); err != nil {
			return nil, fmt.Errorf("merge node from b: %w", err)
		}
	}
	for _, e := range b.GetAllEdges() {
		newEdge := &Edge{
			ID:           prefix + e.ID,
			SourceID:     idMap[e.SourceID],
			TargetID:     idMap[e.TargetID],
			RelationType: e.RelationType,
		}
		if err := merged.AddEdge(newEdge); err != nil {
			return nil, fmt.Errorf("merge edge from b: %w", err)
		}
	}
	return merged, nil
}

// ExtractSubgraph extracts the subgraph containing only the nodes that belong to ruleID.
func (g *Graph) ExtractSubgraph(ruleID string) (*Graph, error) {
	sub := NewGraph()
	// Collect nodes belonging to this rule (prefixed with ruleID)
	for _, n := range g.GetAllNodes() {
		if !strings.HasPrefix(n.ID, ruleID+":") {
			continue
		}
		if err := sub.AddNode(n); err != nil {
			return nil, fmt.Errorf("extract node: %w", err)
		}
	}
	// Collect edges whose both endpoints are in the sub graph
	for _, e := range g.GetAllEdges() {
		if _, srcOk := sub.nodes[e.SourceID]; srcOk {
			if _, tgtOk := sub.nodes[e.TargetID]; tgtOk {
				if err := sub.AddEdge(e); err != nil {
					return nil, fmt.Errorf("extract edge: %w", err)
				}
			}
		}
	}
	return sub, nil
}

// ValidateGraphIntegrity checks that the graph has no dangling edges and all node IDs are unique.
func (g *Graph) ValidateGraphIntegrity() error {
	seenNodeIDs := make(map[string]bool)
	for _, n := range g.GetAllNodes() {
		if seenNodeIDs[n.ID] {
			return fmt.Errorf("duplicate node id: %s", n.ID)
		}
		seenNodeIDs[n.ID] = true
	}
	for _, e := range g.GetAllEdges() {
		if _, ok := g.nodes[e.SourceID]; !ok {
			return fmt.Errorf("edge %s has dangling source node %s", e.ID, e.SourceID)
		}
		if _, ok := g.nodes[e.TargetID]; !ok {
			return fmt.Errorf("edge %s has dangling target node %s", e.ID, e.TargetID)
		}
	}
	return nil
}