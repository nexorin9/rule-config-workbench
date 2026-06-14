package engine

import (
	"fmt"
	"testing"
	"time"
)

// generateTestGraphs creates n test graphs with drug-condition nodes and edges for benchmarking.
func generateTestGraphs(n int) map[string]*Graph {
	graphs := make(map[string]*Graph)
	for i := 0; i < n; i++ {
		g := NewGraph()
		ruleID := fmt.Sprintf("RULE%06d", i)
		// Add 5 nodes per rule
		nodeIDs := make([]string, 5)
		for j := 0; j < 5; j++ {
			nodeType := NodeTypeDrugCondition
			if j%2 == 1 {
				nodeType = NodeTypeDiagnosisCondition
			}
			nodeID := fmt.Sprintf("%s_N%c", ruleID, rune('A'+j))
			nodeIDs[j] = nodeID
			g.AddNode(&Node{
				ID:    nodeID,
				Type:  nodeType,
				Label: fmt.Sprintf("%s 节点 %c", ruleID, rune('A'+j)),
			})
		}
		// Add edges within rule
		edges := [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}}
		for _, e := range edges {
			edgeID := fmt.Sprintf("%s_E%c%c", ruleID, rune('A'+e[0]), rune('A'+e[1]))
			g.AddEdge(&Edge{
				ID:           edgeID,
				SourceID:     nodeIDs[e[0]],
				TargetID:     nodeIDs[e[1]],
				RelationType: EdgeTypeRequires,
			})
		}
		graphs[ruleID] = g
	}
	return graphs
}

// generateLargeReport generates a conflict report with n conflicts for HTML export benchmark.
func generateLargeReport(n int) *ConflictReport {
	report := NewConflictReport()
	report.TotalCheckedPairs = n * (n - 1) / 2
	affectedMap := make(map[string]bool)
	for i := 0; i < n; i++ {
		ruleA := fmt.Sprintf("RULE%06d", i)
		ruleB := fmt.Sprintf("RULE%06d", (i+1)%n)
		affectedMap[ruleA] = true
		affectedMap[ruleB] = true

		severity := SeverityHigh
		if i%3 == 1 {
			severity = SeverityMedium
		} else if i%3 == 2 {
			severity = SeverityLow
		}
		conflictType := ConflictTypeCycle
		if i%4 == 1 {
			conflictType = ConflictTypeInclusion
		} else if i%4 == 2 {
			conflictType = ConflictTypeOverlap
		} else if i%4 == 3 {
			conflictType = ConflictTypeRedundancy
		}
		report.Conflicts = append(report.Conflicts, Conflict{
			Type:        conflictType,
			RuleAID:     ruleA,
			RuleBID:     ruleB,
			Severity:    severity,
			Description: "benchmark conflict description for performance testing",
		})
	}
	for k := range affectedMap {
		report.AffectedRules = append(report.AffectedRules, k)
	}
	report.Summary = report.GenerateConflictSummary()
	return report
}

func Benchmark_ConflictReportToJSON_1000(b *testing.B) {
	report := generateLargeReport(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ConflictReportToJSON(report)
	}
}

func Benchmark_ConflictReportToCSV_1000(b *testing.B) {
	report := generateLargeReport(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ConflictReportToCSV(report)
	}
}

func Benchmark_ConflictReportToHTML_1000(b *testing.B) {
	report := generateLargeReport(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ConflictReportToHTML(report)
	}
}

func Benchmark_ConflictReportToHTML_1000_Runtime(b *testing.B) {
	report := generateLargeReport(1000)
	start := time.Now()
	for i := 0; i < b.N; i++ {
		data, err := ConflictReportToHTML(report)
		if err != nil {
			b.Fatalf("HTML export failed: %v", err)
		}
		if len(data) == 0 {
			b.Fatal("HTML output is empty")
		}
	}
	elapsed := time.Since(start)
	b.ReportMetric(elapsed.Seconds()/float64(b.N)*1000, "ms_per_report")
	// Requirement: 1000 rules → HTML report must complete within 2 seconds
	if elapsed.Seconds() > 2.0 {
		b.Fatalf("HTML benchmark exceeded 2s limit: %v", elapsed)
	}
}

func Benchmark_ExportReport_HTML_1000(b *testing.B) {
	report := generateLargeReport(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data, contentType, err := ExportReport(report, "html")
		if err != nil {
			b.Fatalf("ExportReport failed: %v", err)
		}
		if contentType != "text/html" {
			b.Fatalf("Expected content type text/html, got %s", contentType)
		}
		if len(data) == 0 {
			b.Fatal("HTML output is empty")
		}
	}
}

func Benchmark_ExportReport_JSON_1000(b *testing.B) {
	report := generateLargeReport(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data, contentType, err := ExportReport(report, "json")
		if err != nil {
			b.Fatalf("ExportReport failed: %v", err)
		}
		if contentType != "application/json" {
			b.Fatalf("Expected content type application/json, got %s", contentType)
		}
		if len(data) == 0 {
			b.Fatal("JSON output is empty")
		}
	}
}

func Benchmark_ExportReport_CSV_1000(b *testing.B) {
	report := generateLargeReport(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data, contentType, err := ExportReport(report, "csv")
		if err != nil {
			b.Fatalf("ExportReport failed: %v", err)
		}
		if contentType != "text/csv" {
			b.Fatalf("Expected content type text/csv, got %s", contentType)
		}
		if len(data) == 0 {
			b.Fatal("CSV output is empty")
		}
	}
}

func Benchmark_DetectAllConflicts_1000(b *testing.B) {
	graphs := generateTestGraphs(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		report := DetectAllConflicts(graphs)
		if len(report.Conflicts) == 0 {
			b.Fatal("expected some conflicts")
		}
	}
}

func Benchmark_GenerateResolutionSuggestions(b *testing.B) {
	c := &Conflict{Type: ConflictTypeCycle}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = GenerateResolutionSuggestions(c)
	}
}
