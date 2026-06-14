package engine

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

// GraphVisualizationData is the output structure consumed by the frontend DAG editor.
type GraphVisualizationData struct {
	Nodes   []VisualNode   `json:"nodes"`
	Edges   []VisualEdge   `json:"edges"`
	Metadata VisualMetadata `json:"metadata"`
}

// VisualNode represents a node prepared for rendering.
type VisualNode struct {
	ID       string                 `json:"id"`
	Type     NodeType                `json:"type"`
	Label    string                 `json:"label"`
	X        float64                `json:"x"`
	Y        float64                `json:"y"`
	Style    NodeStyle              `json:"style"`
	Conditions map[string]interface{} `json:"conditions,omitempty"`
}

// NodeStyle holds per-node visual properties.
type NodeStyle struct {
	Color            string  `json:"color"`
	BorderColor      string  `json:"border_color"`
	BackgroundColor  string  `json:"background_color"`
	Icon             string  `json:"icon"`
	FontSize         float64 `json:"font_size"`
	Width            float64 `json:"width"`
	Height           float64 `json:"height"`
	Opacity          float64 `json:"opacity"`
	Highlighted      bool    `json:"highlighted"`
	HighlightColor   string  `json:"highlight_color"`
}

// VisualEdge represents an edge prepared for rendering.
type VisualEdge struct {
	ID           string      `json:"id"`
	SourceID     string      `json:"source_id"`
	TargetID     string      `json:"target_id"`
	RelationType EdgeType    `json:"relation_type"`
	Style        EdgeStyle   `json:"style"`
	Label        string      `json:"label,omitempty"`
}

// EdgeStyle holds per-edge visual properties.
type EdgeStyle struct {
	Stroke        string  `json:"stroke"`
	StrokeWidth   float64 `json:"stroke_width"`
	StrokeDash    string  `json:"stroke_dash"`
	Animated      bool    `json:"animated"`
	MarkerEnd     string  `json:"marker_end"`
	LabelVisible  bool    `json:"label_visible"`
	LabelFontSize float64 `json:"label_font_size"`
}

// VisualMetadata carries graph-level layout metadata.
type VisualMetadata struct {
	NodeCount     int       `json:"node_count"`
	EdgeCount     int       `json:"edge_count"`
	CanvasWidth   float64   `json:"canvas_width"`
	CanvasHeight float64   `json:"canvas_height"`
	GeneratedAt   time.Time `json:"generated_at"`
	LayoutMethod  string    `json:"layout_method"`
}

// MinimapData carries the data needed to render a minimap in the corner of the canvas.
type MinimapData struct {
	Nodes   []MinimapNode `json:"nodes"`
	Edges   []MinimapEdge `json:"edges"`
	ViewportX float64    `json:"viewport_x"`
	ViewportY float64    `json:"viewport_y"`
	ViewportW float64    `json:"viewport_w"`
	ViewportH float64    `json:"viewport_h"`
	Scale     float64    `json:"scale"`
}

// MinimapNode is a stripped-down node for minimap rendering.
type MinimapNode struct {
	ID    string `json:"id"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Color string `json:"color"`
}

// MinimapEdge is a stripped-down edge for minimap rendering.
type MinimapEdge struct {
	ID       string `json:"id"`
	SourceX  float64 `json:"source_x"`
	SourceY float64 `json:"source_y"`
	TargetX float64 `json:"target_x"`
	TargetY float64 `json:"target_y"`
	Color   string `json:"color"`
}

// ConflictHighlightData describes which nodes/edges should be highlighted due to conflicts.
type ConflictHighlightData struct {
	HighlightedNodes []HighlightNode `json:"highlighted_nodes"`
	HighlightedEdges []HighlightEdge `json:"highlighted_edges"`
	TotalConflicts   int             `json:"total_conflicts"`
}

// HighlightNode carries highlight details for a single node.
type HighlightNode struct {
	NodeID   string `json:"node_id"`
	Severity string `json:"severity"` // high / medium / low
	Reason   string `json:"reason"`
}

// HighlightEdge carries highlight details for a single edge.
type HighlightEdge struct {
	EdgeID   string `json:"edge_id"`
	Severity string `json:"severity"`
	Reason   string `json:"reason"`
}

// nodeTypeColors maps NodeType to a default fill color.
var nodeTypeColors = map[NodeType]string{
	NodeTypeDrugCondition:      "#E3F2FD",
	NodeTypeDiagnosisCondition: "#E8F5E9",
	NodeTypeAgeCondition:       "#FFF3E0",
	NodeTypeGenderCondition:    "#F3E5F5",
	NodeTypeCombination:        "#FCE4EC",
}

// nodeTypeIcons maps NodeType to an icon identifier consumed by the frontend.
var nodeTypeIcons = map[NodeType]string{
	NodeTypeDrugCondition:      "drug",
	NodeTypeDiagnosisCondition: "diagnosis",
	NodeTypeAgeCondition:       "age",
	NodeTypeGenderCondition:    "gender",
	NodeTypeCombination:        "combination",
}

// edgeTypeColors maps EdgeType to a default stroke color.
var edgeTypeColors = map[EdgeType]string{
	EdgeTypeRequires:  "#1976D2",
	EdgeTypeConflicts: "#D32F2F",
	EdgeTypeImplies:   "#388E3C",
	EdgeTypeDependsOn: "#F57C00",
}

// ExportForDagEditor converts a Graph into the JSON format expected by the frontend DAG editor.
func ExportForDagEditor(g *Graph) (*GraphVisualizationData, error) {
	if g == nil {
		return nil, fmt.Errorf("graph is nil")
	}

	data, err := GenerateNodePositions(g)
	if err != nil {
		return nil, fmt.Errorf("generate positions: %w", err)
	}

	edges := g.GetAllEdges()
	visualEdges := make([]VisualEdge, 0, len(edges))
	for _, e := range edges {
		style := ComputeEdgeStyle(e)
		visualEdges = append(visualEdges, VisualEdge{
			ID:           e.ID,
			SourceID:     e.SourceID,
			TargetID:     e.TargetID,
			RelationType: e.RelationType,
			Style:        style,
			Label:        edgeLabel(e),
		})
	}

	return &GraphVisualizationData{
		Nodes:   data.Nodes,
		Edges:   visualEdges,
		Metadata: VisualMetadata{
			NodeCount:     len(data.Nodes),
			EdgeCount:     len(visualEdges),
			CanvasWidth:   4000,
			CanvasHeight:  4000,
			GeneratedAt:   time.Now(),
			LayoutMethod:  "force_directed",
		},
	}, nil
}

// GenerateNodePositions runs a simple force-directed layout and returns positioned VisualNodes.
// The algorithm is O(V + E) per iteration and uses a fixed iteration count for predictability.
func GenerateNodePositions(g *Graph) (*GraphVisualizationData, error) {
	if g == nil {
		return nil, fmt.Errorf("graph is nil")
	}

	nodes := g.GetAllNodes()
	if len(nodes) == 0 {
		return &GraphVisualizationData{
			Nodes:   []VisualNode{},
			Edges:   []VisualEdge{},
			Metadata: VisualMetadata{},
		}, nil
	}

	// Initialize positions randomly within a 3000x3000 canvas
	const canvasSize = 3000.0
	pos := make(map[string][2]float64)
	for _, n := range nodes {
		if n.Position != nil {
			if x, ok := n.Position["x"]; ok {
				if y, ok := n.Position["y"]; ok {
					pos[n.ID] = [2]float64{x, y}
					continue
				}
			}
		}
		pos[n.ID] = [2]float64{
			rand.Float64() * canvasSize,
			rand.Float64() * canvasSize,
		}
	}

	// Force-directed layout parameters
	const (
		iterations    = 80
		repulsion     = 5000.0
		attraction    = 0.05
		centerPull    = 0.01
		damping       = 0.85
		minDistance   = 80.0
	)

	vel := make(map[string][2]float64)

	for i := 0; i < iterations; i++ {
		deltaX := make(map[string]float64)
		deltaY := make(map[string]float64)

		// Repulsion between all pairs of nodes
		for _, a := range nodes {
			for _, b := range nodes {
				if a.ID == b.ID {
					continue
				}
				dx := pos[a.ID][0] - pos[b.ID][0]
				dy := pos[a.ID][1] - pos[b.ID][1]
				dist := math.Hypot(dx, dy)
				if dist < 1 {
					dist = 1
				}
				force := repulsion / (dist * dist)
				fx := force * dx / dist
				fy := force * dy / dist
				deltaX[a.ID] += fx
				deltaY[a.ID] += fy
			}
		}

		// Attraction along edges
		for _, e := range g.GetAllEdges() {
			src := e.SourceID
			tgt := e.TargetID
			if _, ok := pos[src]; !ok {
				continue
			}
			if _, ok := pos[tgt]; !ok {
				continue
			}
			dx := pos[tgt][0] - pos[src][0]
			dy := pos[tgt][1] - pos[src][1]
			dist := math.Hypot(dx, dy)
			if dist < 1 {
				dist = 1
			}
			fx := attraction * dx
			fy := attraction * dy
			deltaX[src] += fx
			deltaY[src] += fy
			deltaX[tgt] -= fx
			deltaY[tgt] -= fy
		}

		// Pull toward center
		cx, cy := canvasSize/2, canvasSize/2
		for _, n := range nodes {
			deltaX[n.ID] += (cx - pos[n.ID][0]) * centerPull
			deltaY[n.ID] += (cy - pos[n.ID][1]) * centerPull
		}

		// Apply forces with damping — Go map elements are not addressable,
		// so we read-modify-write via a temporary struct.
		for _, n := range nodes {
			v := vel[n.ID]
			vx := (v[0] + deltaX[n.ID]) * damping
			vy := (v[1] + deltaY[n.ID]) * damping
			vel[n.ID] = [2]float64{vx, vy}

			p := pos[n.ID]
			nx := p[0] + vx
			ny := p[1] + vy
			if nx < 0 {
				nx = 0
			}
			if nx > canvasSize {
				nx = canvasSize
			}
			if ny < 0 {
				ny = 0
			}
			if ny > canvasSize {
				ny = canvasSize
			}
			pos[n.ID] = [2]float64{nx, ny}
		}
	}

	// Build output
	visualNodes := make([]VisualNode, 0, len(nodes))
	for _, n := range nodes {
		x, y := pos[n.ID][0], pos[n.ID][1]
		fillColor, ok := nodeTypeColors[n.Type]
		if !ok {
			fillColor = "#ECEFF1"
		}
		icon, _ := nodeTypeIcons[n.Type]
		style := NodeStyle{
			Color:           darkenColor(fillColor, 0.7),
			BorderColor:     darkenColor(fillColor, 0.5),
			BackgroundColor: fillColor,
			Icon:            icon,
			FontSize:        13,
			Width:           160,
			Height:          60,
			Opacity:         1.0,
		}
		visualNodes = append(visualNodes, VisualNode{
			ID:          n.ID,
			Type:        n.Type,
			Label:       n.Label,
			X:           x,
			Y:           y,
			Style:       style,
			Conditions:  n.Conditions,
		})
	}

	return &GraphVisualizationData{
		Nodes: visualNodes,
		Metadata: VisualMetadata{
			NodeCount:    len(nodes),
			GeneratedAt:  time.Now(),
			LayoutMethod: "force_directed",
		},
	}, nil
}

// ComputeEdgeStyle returns an EdgeStyle appropriate for the given edge.
func ComputeEdgeStyle(e *Edge) EdgeStyle {
	stroke, ok := edgeTypeColors[e.RelationType]
	if !ok {
		stroke = "#90A4AE"
	}

	var strokeDash string
	var animated bool
	switch e.RelationType {
	case EdgeTypeConflicts:
		strokeDash = "5,3"
		animated = true
	case EdgeTypeDependsOn:
		strokeDash = "8,4"
	case EdgeTypeRequires:
		strokeDash = ""
		animated = false
	case EdgeTypeImplies:
		strokeDash = "2,4"
	}

	style := EdgeStyle{
		Stroke:        stroke,
		StrokeWidth:   1.5,
		StrokeDash:    strokeDash,
		Animated:      animated,
		MarkerEnd:     "arrow",
		LabelVisible:  true,
		LabelFontSize: 11,
	}

	return style
}

// GenerateMinimapData produces a lightweight minimap from a GraphVisualizationData.
func GenerateMinimapData(vdata *GraphVisualizationData, viewportW, viewportH float64) *MinimapData {
	if vdata == nil {
		return nil
	}

	// Compute bounding box of all nodes to derive scale
	var minX, maxX, minY, maxY float64 = math.MaxFloat64, 0, math.MaxFloat64, 0
	for _, n := range vdata.Nodes {
		if n.X < minX {
			minX = n.X
		}
		if n.X > maxX {
			maxX = n.X
		}
		if n.Y < minY {
			minY = n.Y
		}
		if n.Y > maxY {
			maxY = n.Y
		}
	}

	bw := maxX - minX
	bh := maxY - minY
	if bw < 1 {
		bw = 1
	}
	if bh < 1 {
		bh = 1
	}

	const minimapW = 200.0
	const minimapH = 150.0
	scale := math.Min(minimapW/bw, minimapH/bh)

	mmNodes := make([]MinimapNode, len(vdata.Nodes))
	for i, n := range vdata.Nodes {
		fillColor, _ := nodeTypeColors[n.Type]
		mmNodes[i] = MinimapNode{
			ID:    n.ID,
			X:     (n.X - minX) * scale,
			Y:     (n.Y - minY) * scale,
			Color: fillColor,
		}
	}

	// Build a quick node-ID → position map
	nodePos := make(map[string][2]float64)
	for _, n := range vdata.Nodes {
		nodePos[n.ID] = [2]float64{n.X, n.Y}
	}

	mmEdges := make([]MinimapEdge, 0, len(vdata.Edges))
	for _, e := range vdata.Edges {
		src, ok := nodePos[e.SourceID]
		if !ok {
			continue
		}
		tgt, ok := nodePos[e.TargetID]
		if !ok {
			continue
		}
		stroke, _ := edgeTypeColors[e.RelationType]
		mmEdges = append(mmEdges, MinimapEdge{
			ID:       e.ID,
			SourceX:  (src[0] - minX) * scale,
			SourceY:  (src[1] - minY) * scale,
			TargetX:  (tgt[0] - minX) * scale,
			TargetY:  (tgt[1] - minY) * scale,
			Color:    stroke,
		})
	}

	return &MinimapData{
		Nodes:      mmNodes,
		Edges:      mmEdges,
		ViewportW:  viewportW,
		ViewportH:  viewportH,
		Scale:      scale,
	}
}

// ExportConflictHighlightData highlights nodes and edges involved in conflicts.
func ExportConflictHighlightData(g *Graph, conflicts []*Conflict) *ConflictHighlightData {
	if g == nil || conflicts == nil {
		return &ConflictHighlightData{}
	}

	nodeSet := make(map[string]bool)
	edgeSet := make(map[string]bool)

	for _, c := range conflicts {
		for _, nid := range []string{c.RuleAID, c.RuleBID} {
			nodeSet[nid] = true
		}
		// Heuristic: any edge connecting the two conflict rules gets highlighted
		for _, e := range g.GetAllEdges() {
			if (e.SourceID == c.RuleAID && e.TargetID == c.RuleBID) ||
				(e.SourceID == c.RuleBID && e.TargetID == c.RuleAID) {
				edgeSet[e.ID] = true
			}
		}
	}

	hn := make([]HighlightNode, 0, len(nodeSet))
	for nid := range nodeSet {
		hn = append(hn, HighlightNode{
			NodeID:   nid,
			Severity: "high",
			Reason:   "involved in conflict",
		})
	}

	he := make([]HighlightEdge, 0, len(edgeSet))
	for eid := range edgeSet {
		he = append(he, HighlightEdge{
			EdgeID:   eid,
			Severity: "high",
			Reason:   "conflict edge",
		})
	}

	return &ConflictHighlightData{
		HighlightedNodes: hn,
		HighlightedEdges: he,
		TotalConflicts:   len(conflicts),
	}
}

// --- Internal helpers ---

func edgeLabel(e *Edge) string {
	switch e.RelationType {
	case EdgeTypeRequires:
		return "需要"
	case EdgeTypeConflicts:
		return "互斥"
	case EdgeTypeImplies:
		return "蕴含"
	case EdgeTypeDependsOn:
		return "依赖"
	default:
		return string(e.RelationType)
	}
}

// darkenColor darkens a hex color by the given factor (0–1).
func darkenColor(hex string, factor float64) string {
	if len(hex) != 7 || hex[0] != '#' {
		return hex
	}
	var r, g, b int
	fmt.Sscanf(hex[1:3], "%02x", &r)
	fmt.Sscanf(hex[3:5], "%02x", &g)
	fmt.Sscanf(hex[5:7], "%02x", &b)

	r = int(math.Max(0, float64(r)*factor))
	g = int(math.Max(0, float64(g)*factor))
	b = int(math.Max(0, float64(b)*factor))

	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}