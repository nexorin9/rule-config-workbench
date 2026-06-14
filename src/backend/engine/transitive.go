package engine

import (
	"fmt"
)

// TransitiveClosure stores the transitive closure of a graph using a matrix representation.
// Matrix[i][j] == true means node i can reach node j.
type TransitiveClosure struct {
	// nodeIDs maintains a consistent ordering of node IDs for matrix indexing.
	nodeIDs []string
	// indexMap provides O(1) lookup from node ID to matrix index.
	indexMap map[string]int
	// matrix is the transitive closure matrix.
	matrix [][]bool
	// nodeCount tracks the number of nodes.
	nodeCount int
}

// NewTransitiveClosure computes the transitive closure of the given graph using Warshall's algorithm.
// Time complexity: O(V^3) where V is the number of nodes.
func NewTransitiveClosure(g *Graph) (*TransitiveClosure, error) {
	if g == nil {
		return nil, fmt.Errorf("graph is nil")
	}

	nodes := g.GetAllNodes()
	n := len(nodes)
	if n == 0 {
		return &TransitiveClosure{
			nodeIDs:  []string{},
			indexMap: map[string]int{},
			matrix:   [][]bool{},
			nodeCount: 0,
		}, nil
	}

	// Build index mapping.
	nodeIDs := make([]string, n)
	indexMap := make(map[string]int, n)
	for i, node := range nodes {
		nodeIDs[i] = node.ID
		indexMap[node.ID] = i
	}

	// Initialize matrix: matrix[i][j] == true if there is a direct edge from i to j.
	matrix := make([][]bool, n)
	for i := range matrix {
		matrix[i] = make([]bool, n)
	}

	// Populate direct edges.
	for _, edge := range g.edges {
		srcIdx, ok1 := indexMap[edge.SourceID]
		dstIdx, ok2 := indexMap[edge.TargetID]
		if ok1 && ok2 {
			matrix[srcIdx][dstIdx] = true
		}
	}

	// Warshall's algorithm: for each k, for each i, for each j, if i reaches k and k reaches j, then i reaches j.
	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			if matrix[i][k] {
				for j := 0; j < n; j++ {
					if matrix[k][j] {
						matrix[i][j] = true
					}
				}
			}
		}
	}

	return &TransitiveClosure{
		nodeIDs:  nodeIDs,
		indexMap: indexMap,
		matrix:   matrix,
		nodeCount: n,
	}, nil
}

// CanReach checks if there is a path from node A to node B (transitive).
// Returns false if either node ID is unknown.
func (tc *TransitiveClosure) CanReach(nodeAID, nodeBID string) (bool, error) {
	srcIdx, ok1 := tc.indexMap[nodeAID]
	dstIdx, ok2 := tc.indexMap[nodeBID]
	if !ok1 {
		return false, fmt.Errorf("unknown source node ID: %s", nodeAID)
	}
	if !ok2 {
		return false, fmt.Errorf("unknown target node ID: %s", nodeBID)
	}
	return tc.matrix[srcIdx][dstIdx], nil
}

// GetReachableNodes returns all nodes reachable from the given node.
func (tc *TransitiveClosure) GetReachableNodes(nodeID string) ([]string, error) {
	srcIdx, ok := tc.indexMap[nodeID]
	if !ok {
		return nil, fmt.Errorf("unknown node ID: %s", nodeID)
	}
	var reachable []string
	for j := 0; j < tc.nodeCount; j++ {
		if tc.matrix[srcIdx][j] && j != srcIdx {
			reachable = append(reachable, tc.nodeIDs[j])
		}
	}
	return reachable, nil
}

// GetAncestors returns all nodes that can reach the given node (reverse reachable).
func (tc *TransitiveClosure) GetAncestors(nodeID string) ([]string, error) {
	dstIdx, ok := tc.indexMap[nodeID]
	if !ok {
		return nil, fmt.Errorf("unknown node ID: %s", nodeID)
	}
	var ancestors []string
	for i := 0; i < tc.nodeCount; i++ {
		if tc.matrix[i][dstIdx] && i != dstIdx {
			ancestors = append(ancestors, tc.nodeIDs[i])
		}
	}
	return ancestors, nil
}

// GetDescendants returns all nodes reachable from the given node (same as GetReachableNodes).
func (tc *TransitiveClosure) GetDescendants(nodeID string) ([]string, error) {
	return tc.GetReachableNodes(nodeID)
}

// IncrementalUpdate updates the transitive closure when a new edge is added.
// For simplicity, this recomputes the closure; a production implementation could
// use incremental algorithms for better performance on large graphs.
func (tc *TransitiveClosure) IncrementalUpdate(g *Graph, newEdge *Edge) error {
	if g == nil || newEdge == nil {
		return fmt.Errorf("graph or edge is nil")
	}

	srcIdx, ok1 := tc.indexMap[newEdge.SourceID]
	dstIdx, ok2 := tc.indexMap[newEdge.TargetID]
	if !ok1 || !ok2 {
		// If the edge involves a new node, recompute from scratch.
		updated, err := NewTransitiveClosure(g)
		if err != nil {
			return err
		}
		*tc = *updated
		return nil
	}

	// Mark new direct reachability.
	tc.matrix[srcIdx][dstIdx] = true

	// Propagate new reachability: if i can reach src, and dst can reach j, then i can reach j.
	n := tc.nodeCount
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if tc.matrix[i][srcIdx] && tc.matrix[dstIdx][j] {
				tc.matrix[i][j] = true
			}
		}
	}

	return nil
}

// NodeCount returns the number of nodes in the closure.
func (tc *TransitiveClosure) NodeCount() int {
	return tc.nodeCount
}