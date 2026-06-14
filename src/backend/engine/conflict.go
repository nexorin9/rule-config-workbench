package engine

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type ConflictType string

const (
	ConflictTypeCycle      ConflictType = "cycle_conflict"
	ConflictTypeInclusion ConflictType = "inclusion_conflict"
	ConflictTypeOverlap   ConflictType = "overlap_conflict"
	ConflictTypeRedundancy ConflictType = "redundancy_conflict"
)

type Severity string

const (
	SeverityHigh   Severity = "high"
	SeverityMedium Severity = "medium"
	SeverityLow    Severity = "low"
)

type Conflict struct {
	Type        ConflictType `json:"type"`
	RuleAID     string      `json:"rule_a_id"`
	RuleBID     string      `json:"rule_b_id"`
	Severity    Severity    `json:"severity"`
	Description string     `json:"description"`
}

// NodeSet is a helper for efficient set operations on node IDs within conflict detection
type NodeSet map[string]bool

// Add adds a node ID to the set
func (ns NodeSet) Add(id string) {
	ns[id] = true
}

// Contains checks if a node ID is in the set
func (ns NodeSet) Contains(id string) bool {
	return ns[id]
}

// Size returns the number of elements in the set
func (ns NodeSet) Size() int {
	return len(ns)
}

// IsSubsetOf checks if ns is a subset of other (ns ⊆ other)
func (ns NodeSet) IsSubsetOf(other NodeSet) bool {
	for k := range ns {
		if !other[k] {
			return false
		}
	}
	return true
}

// IsStrictSubsetOf checks if ns is a strict subset of other (ns ⊂ other)
func (ns NodeSet) IsStrictSubsetOf(other NodeSet) bool {
	return ns.Size() < other.Size() && ns.IsSubsetOf(other)
}

// Equals checks if two sets are equal
func (ns NodeSet) Equals(other NodeSet) bool {
	return ns.Size() == other.Size() && ns.IsSubsetOf(other)
}

// Intersection returns the intersection of two sets (ns ∩ other)
func (ns NodeSet) Intersection(other NodeSet) NodeSet {
	result := make(NodeSet)
	for k := range ns {
		if other[k] {
			result[k] = true
		}
	}
	return result
}

// Difference returns the difference of two sets (ns - other)
func (ns NodeSet) Difference(other NodeSet) NodeSet {
	result := make(NodeSet)
	for k := range ns {
		if !other[k] {
			result[k] = true
		}
	}
	return result
}

// ToSlice converts the set to a sorted slice of node IDs
func (ns NodeSet) ToSlice() []string {
	result := make([]string, 0, len(ns))
	for k := range ns {
		result = append(result, k)
	}
	sort.Strings(result)
	return result
}

// GraphToNodeSet converts a Graph's node map to a NodeSet
func GraphToNodeSet(g *Graph) NodeSet {
	ns := make(NodeSet)
	for id := range g.nodes {
		ns.Add(id)
	}
	return ns
}

// CheckInclusionConflict checks if rule A's node set is a strict subset of rule B's node set.
// Returns true when A ⊂ B (A is a strict subset of B).
func CheckInclusionConflict(gA, gB *Graph) bool {
	setA := GraphToNodeSet(gA)
	setB := GraphToNodeSet(gB)
	return setA.IsStrictSubsetOf(setB)
}

// CheckEqualSets checks if two rule node sets are exactly equal (→ redundancy).
// Returns true when A == B.
func CheckEqualSets(gA, gB *Graph) bool {
	setA := GraphToNodeSet(gA)
	setB := GraphToNodeSet(gB)
	return setA.Equals(setB)
}

// CheckPartialOverlap checks if two rules have intersecting nodes but neither is a subset
// of the other. Returns true when A ∩ B ≠ ∅ and neither A ⊂ B nor B ⊂ A and A ≠ B.
func CheckPartialOverlap(gA, gB *Graph) bool {
	setA := GraphToNodeSet(gA)
	setB := GraphToNodeSet(gB)
	intersection := setA.Intersection(setB)
	// Has overlap AND not a strict subset relationship AND not equal sets
	return intersection.Size() > 0 && !setA.Equals(setB) && !setA.IsStrictSubsetOf(setB) && !setB.IsStrictSubsetOf(setA)
}

// InclusionPath represents a path showing how one rule includes another
type InclusionPath struct {
	RuleAID       string   `json:"rule_a_id"`
	RuleBID       string   `json:"rule_b_id"`
	ExclusiveToA []string `json:"exclusive_to_a"` // nodes only in A
	ExclusiveToB []string `json:"exclusive_to_b"` // nodes only in B
	CommonNodes  []string `json:"common_nodes"`    // nodes in both
}

// GetInclusionPath returns detailed inclusion relationship between two rules.
func GetInclusionPath(ruleAID, ruleBID string, gA, gB *Graph) *InclusionPath {
	setA := GraphToNodeSet(gA)
	setB := GraphToNodeSet(gB)
	return &InclusionPath{
		RuleAID:       ruleAID,
		RuleBID:       ruleBID,
		ExclusiveToA: setA.Difference(setB).ToSlice(),
		ExclusiveToB: setB.Difference(setA).ToSlice(),
		CommonNodes:   setA.Intersection(setB).ToSlice(),
	}
}

type ConflictReport struct {
	Conflicts       []Conflict `json:"conflicts"`
	Summary         string     `json:"summary"`
	AffectedRules   []string   `json:"affected_rules"`
	TotalCheckedPairs int       `json:"total_checked_pairs"`
}

type ConflictDetail struct {
	ConflictNodes []string `json:"conflict_nodes"`
	RulePath      []string `json:"rule_path"`
	Suggestion    string   `json:"suggestion"`
}

func NewConflictReport() *ConflictReport {
	return &ConflictReport{
		Conflicts:     []Conflict{},
		AffectedRules: []string{},
	}
}

// DetectAllConflicts performs O(n²) pair-wise conflict detection across all rules.
// Cycle detection per graph is done once and cached via precomputedHasCycle.
func DetectAllConflicts(graphs map[string]*Graph) *ConflictReport {
	report := NewConflictReport()
	ruleIDs := make([]string, 0, len(graphs))
	for rid := range graphs {
		ruleIDs = append(ruleIDs, rid)
	}
	report.TotalCheckedPairs = len(ruleIDs) * (len(ruleIDs) - 1) / 2

	// Pre-compute NodeSet and cycle-has-cycle once per graph (O(n × dfs))
	type ruleMeta struct {
		nodeSet   NodeSet
		hasCycle  bool
	}
	meta := make(map[string]*ruleMeta, len(graphs))
	var metaMu sync.Mutex

	// hasCycleDFS is a non-recursive DFS that sets color to BLACK on completion
	// and reports whether any gray edge was found (cycle detected).
	hasCycleDFS := func(g *Graph) bool {
		color := make(map[string]int)
		for _, n := range g.nodes {
			color[n.ID] = 0 // WHITE
		}
		for _, n := range g.nodes {
			if color[n.ID] != 0 {
				continue
			}
			// BFS-style stack to avoid deep recursion
			type frame struct {
				nodeID string
				iter   int
			}
			stack := []frame{{nodeID: n.ID, iter: 0}}
			parent := map[string]string{n.ID: ""}
			color[n.ID] = 1 // GRAY
			for len(stack) > 0 {
				f := &stack[len(stack)-1]
				if f.iter == 0 {
					// Process edges on first visit
				}
				edges := g.adj[f.nodeID]
				f.iter++
				if f.iter > len(edges) {
					color[f.nodeID] = 2 // BLACK
					stack = stack[:len(stack)-1]
					continue
				}
				e := edges[f.iter-1]
				if color[e.TargetID] == 1 {
					return true // cycle found
				}
				if color[e.TargetID] == 0 {
					color[e.TargetID] = 1
					parent[e.TargetID] = f.nodeID
					stack = append(stack, frame{nodeID: e.TargetID, iter: 0})
				}
			}
		}
		return false
	}

	for _, rid := range ruleIDs {
		g := graphs[rid]
		m := &ruleMeta{
			nodeSet:  GraphToNodeSet(g),
			hasCycle: hasCycleDFS(g),
		}
		metaMu.Lock()
		meta[rid] = m
		metaMu.Unlock()
	}

	for i := 0; i < len(ruleIDs); i++ {
		for j := i + 1; j < len(ruleIDs); j++ {
			ra := ruleIDs[i]
			rb := ruleIDs[j]
			gA := graphs[ra]
			gB := graphs[rb]
			mA := meta[ra]
			mB := meta[rb]

			// Only need cross-rule cycle check if at least one graph has internal cycles
			if mA.hasCycle || mB.hasCycle {
				cycles := detectCrossRuleCyclesFast(gA, gB)
				for _, cycle := range cycles {
					report.Conflicts = append(report.Conflicts, Conflict{
						Type:        ConflictTypeCycle,
						RuleAID:     ra,
						RuleBID:     rb,
						Severity:    SeverityHigh,
						Description: fmt.Sprintf("cross-rule cycle detected: %s", strings.Join(cycle, " -> ")),
					})
				}
			}

			// Use pre-computed NodeSets for fast conflict checks
			setA, setB := mA.nodeSet, mB.nodeSet

			// Check inclusion (A ⊂ B)
			if setA.IsStrictSubsetOf(setB) {
				report.Conflicts = append(report.Conflicts, Conflict{
					Type:        ConflictTypeInclusion,
					RuleAID:     ra,
					RuleBID:     rb,
					Severity:    SeverityMedium,
					Description: fmt.Sprintf("rule %s is a strict subset of rule %s", ra, rb),
				})
			}

			// Check partial overlap
			intersection := setA.Intersection(setB)
			if intersection.Size() > 0 && !setA.Equals(setB) && !setA.IsStrictSubsetOf(setB) && !setB.IsStrictSubsetOf(setA) {
				report.Conflicts = append(report.Conflicts, Conflict{
					Type:        ConflictTypeOverlap,
					RuleAID:     ra,
					RuleBID:     rb,
					Severity:    SeverityLow,
					Description: fmt.Sprintf("rule %s and rule %s have overlapping nodes but are not subsets of each other", ra, rb),
				})
			}

			// Check redundancy (equal sets)
			if setA.Equals(setB) {
				report.Conflicts = append(report.Conflicts, Conflict{
					Type:        ConflictTypeRedundancy,
					RuleAID:     ra,
					RuleBID:     rb,
					Severity:    SeverityLow,
					Description: fmt.Sprintf("rule %s and rule %s have identical node sets", ra, rb),
				})
			}
		}
	}

	affected := make(map[string]bool)
	for _, c := range report.Conflicts {
		affected[c.RuleAID] = true
		affected[c.RuleBID] = true
	}
	for k := range affected {
		report.AffectedRules = append(report.AffectedRules, k)
	}
	sort.Strings(report.AffectedRules)

	return report
}

func detectCrossRuleCycles(gA, gB *Graph) [][]string {
	var cycles [][]string

	detectCyclesInGraph(gA, &cycles)
	detectCyclesInGraph(gB, &cycles)

	// Check cross-rule edges for cycles
	for _, e := range gA.GetAllEdges() {
		if _, exists := gB.nodes[e.TargetID]; exists {
			for _, e2 := range gB.GetAllEdges() {
				if e2.TargetID == e.SourceID {
					cycles = append(cycles, []string{e.SourceID, e.TargetID})
				}
			}
		}
	}
	return cycles
}

// detectCrossRuleCyclesFast checks cross-rule cycles WITHOUT re-running DFS on gA/gB.
// It only checks cross-rule edge patterns that could form cycles between the two graphs.
func detectCrossRuleCyclesFast(gA, gB *Graph) [][]string {
	var cycles [][]string

	// Build a set of all node IDs in B for O(1) lookup
	nodesB := make(map[string]bool)
	for id := range gB.nodes {
		nodesB[id] = true
	}

	// Build a reverse index: for each node in B, what are its incoming edges' sources?
	incomingB := make(map[string][]string)
	for _, e := range gB.GetAllEdges() {
		incomingB[e.TargetID] = append(incomingB[e.TargetID], e.SourceID)
	}

	// For each edge e in A that points INTO B's node space, check if B has a path back to e.SourceID
	for _, e := range gA.GetAllEdges() {
		if nodesB[e.TargetID] {
			// e goes from A to B; check if B has a path from e.TargetID back to e.SourceID
			if hasPathTo(gB, e.TargetID, e.SourceID, make(map[string]bool)) {
				cycles = append(cycles, []string{e.SourceID, e.TargetID})
			}
		}
	}

	return cycles
}

// hasPathTo checks if there's a path from src to dst in g (recursive DFS, bounded by graph size).
func hasPathTo(g *Graph, src, dst string, visited map[string]bool) bool {
	if src == dst {
		return true
	}
	if visited[src] {
		return false
	}
	visited[src] = true
	for _, e := range g.adj[src] {
		if hasPathTo(g, e.TargetID, dst, visited) {
			return true
		}
	}
	return false
}

func detectCyclesInGraph(g *Graph, cycles *[][]string) {
	WHITE, GRAY, BLACK := 0, 1, 2
	color := make(map[string]int)
	for _, n := range g.nodes {
		color[n.ID] = WHITE
	}

	var dfs func(nodeID string, path []string) bool
	dfs = func(nodeID string, path []string) bool {
		color[nodeID] = GRAY
		path = append(path, nodeID)

		for _, e := range g.adj[nodeID] {
			if color[e.TargetID] == GRAY {
				cycleStart := -1
				for i, nid := range path {
					if nid == e.TargetID {
						cycleStart = i
						break
					}
				}
				if cycleStart >= 0 {
					cycle := append(path[cycleStart:], e.TargetID)
					*cycles = append(*cycles, cycle)
				}
				return true
			}
			if color[e.TargetID] == WHITE {
				if dfs(e.TargetID, path) {
					return true
				}
			}
		}
		color[nodeID] = BLACK
		return false
	}

	for _, n := range g.nodes {
		if color[n.ID] == WHITE {
			dfs(n.ID, []string{})
		}
	}
}

func (r *ConflictReport) GenerateConflictSummary() string {
	typeCount := make(map[ConflictType]int)
	for _, c := range r.Conflicts {
		typeCount[c.Type]++
	}
	var parts []string
	for t, n := range typeCount {
		parts = append(parts, fmt.Sprintf("%s: %d", t, n))
	}
	return fmt.Sprintf("Total %d conflicts affecting %d rules: %s",
		len(r.Conflicts), len(r.AffectedRules), strings.Join(parts, ", "))
}

func ConflictReportToJSON(report *ConflictReport) ([]byte, error) {
	data := struct {
		Conflicts       []Conflict `json:"conflicts"`
		Summary         string     `json:"summary"`
		AffectedRules   []string   `json:"affected_rules"`
		TotalCheckedPairs int       `json:"total_checked_pairs"`
		GeneratedAt     string     `json:"generated_at"`
	}{
		Conflicts:         report.Conflicts,
		Summary:           report.Summary,
		AffectedRules:     report.AffectedRules,
		TotalCheckedPairs: report.TotalCheckedPairs,
		GeneratedAt:       time.Now().Format(time.RFC3339),
	}
	return json.MarshalIndent(data, "", "  ")
}

func ConflictReportToCSV(report *ConflictReport) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	// Write header
	if err := writer.Write([]string{"type", "rule_a_id", "rule_b_id", "severity", "description"}); err != nil {
		return nil, err
	}
	// Write data rows
	for _, c := range report.Conflicts {
		row := []string{
			string(c.Type),
			c.RuleAID,
			c.RuleBID,
			string(c.Severity),
			c.Description,
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	return buf.Bytes(), nil
}

// ConflictReportToHTML generates an HTML conflict report with color-coded severity,
// sortable tables, and clickable detail expansion.
func ConflictReportToHTML(report *ConflictReport) ([]byte, error) {
	// Group conflicts by type
	typeGroups := make(map[ConflictType][]Conflict)
	for _, c := range report.Conflicts {
		typeGroups[c.Type] = append(typeGroups[c.Type], c)
	}

	var sb strings.Builder
	sb.WriteString(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>医保规则冲突报告</title>
<style>
body{font-family:"Microsoft YaHei",Arial,sans-serif;margin:20px;background:#f9fafb;color:#1f2937}
h1{color:#111827;border-bottom:2px solid #3b82f6;padding-bottom:8px}
h2{color:#374151;margin-top:24px}
table{width:100%;border-collapse:collapse;margin-top:8px;background:#fff;border-radius:8px;overflow:hidden;box-shadow:0 1px 3px rgba(0,0,0,.1)}
th{background:#3b82f6;color:#fff;padding:10px 12px;text-align:left;font-weight:600}
td{padding:9px 12px;border-bottom:1px solid #e5e7eb}
tr:hover{background:#f3f4f6}
tr:last-child td{border-bottom:none}
.severity-high td:first-child{color:#dc2626;font-weight:700}
.severity-medium td:first-child{color:#f59e0b;font-weight:700}
.severity-low td:first-child{color:#22c55e;font-weight:700}
.badge{display:inline-block;padding:2px 8px;border-radius:12px;font-size:12px;font-weight:600;color:#fff}
.bg-high{background:#dc2626}
.bg-medium{background:#f59e0b}
.bg-low{background:#22c55e}
.summary{margin:16px 0;padding:12px 16px;background:#eff6ff;border-left:4px solid #3b82f6;border-radius:4px}
.summary span{font-weight:600;color:#1d4ed8}
.toggle{cursor:pointer;color:#3b82f6;text-decoration:underline}
.detail-row{display:none}
.detail-row td{padding:12px 12px 12px 36px;background:#f8fafc;font-size:13px;color:#4b5563}
</style>
</head>
<body>
<h1>医保规则冲突报告</h1>
<div class="summary">
  共发现 <span>`)
	sb.WriteString(fmt.Sprintf("%d</span> 个冲突，影响 <span>%d</span> 条规则，已检测 <span>%d</span> 个规则对。",
		len(report.Conflicts), len(report.AffectedRules), report.TotalCheckedPairs))
	sb.WriteString(`</div>
`)

	for _, ct := range []ConflictType{ConflictTypeCycle, ConflictTypeInclusion, ConflictTypeOverlap, ConflictTypeRedundancy} {
		conflicts, ok := typeGroups[ct]
		if !ok || len(conflicts) == 0 {
			continue
		}
		typeLabel := map[ConflictType]string{
			ConflictTypeCycle:      "环冲突",
			ConflictTypeInclusion:  "包含关系冲突",
			ConflictTypeOverlap:    "交叉重叠冲突",
			ConflictTypeRedundancy: "冗余规则冲突",
		}[ct]

		sb.WriteString(fmt.Sprintf(`<h2>%s（共 %d 项）</h2>
<table>
<thead><tr><th>严重程度</th><th>规则 A</th><th>规则 B</th><th>说明</th><th>操作</th></tr></thead>
<tbody>
`, typeLabel, len(conflicts)))

		for _, c := range conflicts {
			badgeClass := map[Severity]string{
				SeverityHigh:   "bg-high",
				SeverityMedium: "bg-medium",
				SeverityLow:    "bg-low",
			}[c.Severity]
			rowClass := map[Severity]string{
				SeverityHigh:   "severity-high",
				SeverityMedium: "severity-medium",
				SeverityLow:    "severity-low",
			}[c.Severity]

			sb.WriteString(fmt.Sprintf(`<tr class="%s">
<td><span class="badge %s">%s</span></td>
<td>%s</td>
<td>%s</td>
<td>%s</td>
<td><span class="toggle" onclick="toggleDetail('%s')">查看详情</span></td>
</tr>
<tr class="detail-row" id="detail_%s">
<td colspan="5">
<strong>建议处理：</strong>%s
</td>
</tr>
`,
				rowClass, badgeClass, c.Severity,
				c.RuleAID, c.RuleBID, c.Description,
				c.RuleAID+"_"+c.RuleBID,
				c.RuleAID+"_"+c.RuleBID,
				GenerateResolutionSuggestions(&c)))
		}
		sb.WriteString("</tbody></table>")
	}

	// If no conflicts found, show empty state table
	if len(typeGroups) == 0 {
		sb.WriteString(`<h2>无冲突</h2>
<table>
<thead><tr><th>状态</th></tr></thead>
<tbody>
<tr><td style="text-align:center;color:#6b7280;padding:20px">未检测到规则冲突，系统运行正常。</td></tr>
</tbody></table>`)
	}

	sb.WriteString(`
<script>
function toggleDetail(id){
  var row=document.getElementById('detail_'+id);
  row.style.display=row.style.display==='table-row'?'none':'table-row';
}
</script>
</body></html>`)

	return []byte(sb.String()), nil
}

// ExportReport exports a ConflictReport in the specified format (json/html/csv).
func ExportReport(report *ConflictReport, format string) ([]byte, string, error) {
	switch strings.ToLower(format) {
	case "json":
		data, err := ConflictReportToJSON(report)
		return data, "application/json", err
	case "html":
		data, err := ConflictReportToHTML(report)
		return data, "text/html", err
	case "csv":
		data, err := ConflictReportToCSV(report)
		return data, "text/csv", err
	default:
		return nil, "", fmt.Errorf("unsupported format: %s", format)
	}
}

func GenerateResolutionSuggestions(c *Conflict) string {
	switch c.Type {
	case ConflictTypeCycle:
		return "建议移除环中的互斥边或拆分规则"
	case ConflictTypeInclusion:
		return "建议合并或删除冗余的包含关系规则"
	case ConflictTypeRedundancy:
		return "建议删除重复规则"
	default:
		return "请人工审查此冲突"
	}
}

// DetectCyclesOnly detects only cycle conflicts among all rule pairs.
// Returns a ConflictReport containing only cycle-type conflicts.
func DetectCyclesOnly(graphs map[string]*Graph) *ConflictReport {
	report := NewConflictReport()
	ruleIDs := make([]string, 0, len(graphs))
	for rid := range graphs {
		ruleIDs = append(ruleIDs, rid)
	}
	report.TotalCheckedPairs = len(ruleIDs) * (len(ruleIDs) - 1) / 2

	// Detect intra-graph cycles (within each single graph)
	for _, rid := range ruleIDs {
		g := graphs[rid]
		if g == nil {
			continue
		}
		var cycles [][]string
		detectCyclesInGraph(g, &cycles)
		for _, cycle := range cycles {
			report.Conflicts = append(report.Conflicts, Conflict{
				Type:       ConflictTypeCycle,
				RuleAID:    rid,
				RuleBID:    rid,
				Severity:   SeverityHigh,
				Description: fmt.Sprintf("cycle detected: %s", strings.Join(cycle, " -> ")),
			})
		}
	}

	// Detect cross-rule cycles (between different graphs)
	for i := 0; i < len(ruleIDs); i++ {
		for j := i + 1; j < len(ruleIDs); j++ {
			ra := ruleIDs[i]
			rb := ruleIDs[j]
			gA := graphs[ra]
			gB := graphs[rb]

			if gA == nil || gB == nil {
				continue
			}

			cycles := detectCrossRuleCycles(gA, gB)
			for _, cycle := range cycles {
				report.Conflicts = append(report.Conflicts, Conflict{
					Type:       ConflictTypeCycle,
					RuleAID:    ra,
					RuleBID:    rb,
					Severity:   SeverityHigh,
					Description: fmt.Sprintf("cross-rule cycle detected: %s", strings.Join(cycle, " -> ")),
				})
			}
		}
	}

	affected := make(map[string]bool)
	for _, c := range report.Conflicts {
		affected[c.RuleAID] = true
		affected[c.RuleBID] = true
	}
	for k := range affected {
		report.AffectedRules = append(report.AffectedRules, k)
	}
	sort.Strings(report.AffectedRules)

	return report
}

// DetectInclusionOnly detects only inclusion conflicts among all rule pairs.
// Returns a ConflictReport containing only inclusion-type conflicts.
func DetectInclusionOnly(graphs map[string]*Graph) *ConflictReport {
	report := NewConflictReport()
	ruleIDs := make([]string, 0, len(graphs))
	for rid := range graphs {
		ruleIDs = append(ruleIDs, rid)
	}
	report.TotalCheckedPairs = len(ruleIDs) * (len(ruleIDs) - 1) / 2

	for i := 0; i < len(ruleIDs); i++ {
		for j := i + 1; j < len(ruleIDs); j++ {
			ra := ruleIDs[i]
			rb := ruleIDs[j]
			gA := graphs[ra]
			gB := graphs[rb]

			if gA == nil || gB == nil {
				continue
			}

			if CheckInclusionConflict(gA, gB) {
				report.Conflicts = append(report.Conflicts, Conflict{
					Type:       ConflictTypeInclusion,
					RuleAID:    ra,
					RuleBID:    rb,
					Severity:   SeverityMedium,
					Description: fmt.Sprintf("rule %s is a strict subset of rule %s", ra, rb),
				})
			}
		}
	}

	affected := make(map[string]bool)
	for _, c := range report.Conflicts {
		affected[c.RuleAID] = true
		affected[c.RuleBID] = true
	}
	for k := range affected {
		report.AffectedRules = append(report.AffectedRules, k)
	}
	sort.Strings(report.AffectedRules)

	return report
}

// DetectRedundancyOnly detects only redundancy (equal node set) conflicts.
// Returns a ConflictReport containing only redundancy-type conflicts.
func DetectRedundancyOnly(graphs map[string]*Graph) *ConflictReport {
	report := NewConflictReport()
	ruleIDs := make([]string, 0, len(graphs))
	for rid := range graphs {
		ruleIDs = append(ruleIDs, rid)
	}
	report.TotalCheckedPairs = len(ruleIDs) * (len(ruleIDs) - 1) / 2

	for i := 0; i < len(ruleIDs); i++ {
		for j := i + 1; j < len(ruleIDs); j++ {
			ra := ruleIDs[i]
			rb := ruleIDs[j]
			gA := graphs[ra]
			gB := graphs[rb]

			if gA == nil || gB == nil {
				continue
			}

			if CheckEqualSets(gA, gB) {
				report.Conflicts = append(report.Conflicts, Conflict{
					Type:       ConflictTypeRedundancy,
					RuleAID:    ra,
					RuleBID:    rb,
					Severity:   SeverityLow,
					Description: fmt.Sprintf("rule %s and rule %s have identical node sets", ra, rb),
				})
			}
		}
	}

	affected := make(map[string]bool)
	for _, c := range report.Conflicts {
		affected[c.RuleAID] = true
		affected[c.RuleBID] = true
	}
	for k := range affected {
		report.AffectedRules = append(report.AffectedRules, k)
	}
	sort.Strings(report.AffectedRules)

	return report
}

// FilterBySeverity returns a new ConflictReport containing only conflicts
// with the specified severity level.
func (r *ConflictReport) FilterBySeverity(sev Severity) *ConflictReport {
	filtered := &ConflictReport{
		Conflicts:       []Conflict{},
		AffectedRules:   []string{},
		TotalCheckedPairs: r.TotalCheckedPairs,
	}

	seen := make(map[string]bool)
	for _, c := range r.Conflicts {
		if c.Severity == sev {
			filtered.Conflicts = append(filtered.Conflicts, c)
			seen[c.RuleAID] = true
			seen[c.RuleBID] = true
		}
	}
	for k := range seen {
		filtered.AffectedRules = append(filtered.AffectedRules, k)
	}
	sort.Strings(filtered.AffectedRules)

	return filtered
}