package engine

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"time"
)

// Simulator 规则仿真器：加载规则包，对测试用例执行规则检查
type Simulator struct {
	RulePackage *RulePackage
}

// SimCaseRequest 单条医嘱仿真请求
type SimCaseRequest struct {
	CaseID        string `json:"case_id"`
	DrugCode      string `json:"drug_code"`
	DiagnosisCode string `json:"diagnosis_code"`
	PatientAge    int    `json:"patient_age"`
	PatientGender string `json:"patient_gender"`
	ProvinceCode  string `json:"province_code"`
}

// SimCaseResult 单条医嘱仿真结果
type SimCaseResult struct {
	CaseID          string   `json:"case_id"`
	Allowed         bool     `json:"allowed"`
	BlockingRules   []string `json:"blocking_rules"`
	BlockingReasons []string `json:"blocking_reasons"`
	MatchedRules    []string `json:"matched_rules"`
	ConfidenceScore float64  `json:"confidence_score"`
	Timestamp       string   `json:"timestamp"`
}

// SimReport 批量仿真报告
type SimReport struct {
	TotalCases        int            `json:"total_cases"`
	AllowedCases      int            `json:"allowed_cases"`
	BlockedCases      int            `json:"blocked_cases"`
	BlockRate         float64        `json:"block_rate"`
	BlockReasonDist   map[string]int `json:"block_reason_dist"`
	BlockingRulesDist map[string]int `json:"blocking_rules_dist"`
	Cases              []SimCaseResult `json:"cases"`
	GeneratedAt       string         `json:"generated_at"`
}

// NewSimulator 创建仿真器实例
func NewSimulator() *Simulator {
	return &Simulator{
		RulePackage: nil,
	}
}

// LoadRulePackage 加载规则包，注册全局图谱
func (s *Simulator) LoadRulePackage(pkg *RulePackage) error {
	if pkg == nil {
		return fmt.Errorf("rule package is nil")
	}
	s.RulePackage = pkg

	// 将每个规则注册到全局图谱映射
	for _, r := range pkg.Rules {
		if r.Graph != nil {
			RegisterRuleGraph(r.ID, r.Graph)
		}
	}
	return nil
}

// SimulateRequest 对单条医嘱执行规则检查
func (s *Simulator) SimulateRequest(req *SimCaseRequest) (*SimCaseResult, error) {
	if req == nil {
		return nil, fmt.Errorf("request is nil")
	}

	patient := &PatientInfo{
		Age:      req.PatientAge,
		Gender:   req.PatientGender,
	}

	// 找匹配的规则
	candidates := FindMatchingRules(req.DrugCode, req.DiagnosisCode)
	if len(candidates) == 0 {
		return &SimCaseResult{
			CaseID:          req.CaseID,
			Allowed:        true,
			BlockingRules:   []string{},
			BlockingReasons: []string{},
			MatchedRules:   []string{},
			ConfidenceScore: 0,
			Timestamp:      time.Now().Format(time.RFC3339),
		}, nil
	}

	// 过滤前提条件满足的规则
	applicable := FilterApplicableRules(candidates, patient)

	// 如果没有适用的规则，则通过（没有互斥条件被触发）
	if len(applicable) == 0 {
		return &SimCaseResult{
			CaseID:          req.CaseID,
			Allowed:        true,
			BlockingRules:   []string{},
			BlockingReasons: []string{},
			MatchedRules:   candidates,
			ConfidenceScore: 0.3,
			Timestamp:      time.Now().Format(time.RFC3339),
		}, nil
	}

	// 检查是否有冲突规则被触发
	var blockingRules []string
	var blockingReasons []string

	for _, ruleID := range applicable {
		g, ok := globalRuleGraphs[ruleID]
		if !ok {
			continue
		}
		cycles := g.DetectAllCycles()
		if len(cycles) > 0 {
			blockingRules = append(blockingRules, ruleID)
			blockingReasons = append(blockingReasons, fmt.Sprintf("规则 %s 存在循环依赖", ruleID))
		}
	}

	allowed := len(blockingRules) == 0

	// 评分：取排名第一的规则的匹配度
	topRuleID := GetTopMatchingRule(applicable)
	score := 0.5
	if topRuleID != "" {
		score = 0.8
	}

	return &SimCaseResult{
		CaseID:          req.CaseID,
		Allowed:        allowed,
		BlockingRules:   uniqueStrings(blockingRules),
		BlockingReasons: blockingReasons,
		MatchedRules:   uniqueStrings(candidates),
		ConfidenceScore: score,
		Timestamp:      time.Now().Format(time.RFC3339),
	}, nil
}

// BatchSimulate 批量执行仿真
func (s *Simulator) BatchSimulate(requests []*SimCaseRequest) *SimReport {
	report := &SimReport{
		BlockReasonDist:   make(map[string]int),
		BlockingRulesDist: make(map[string]int),
		Cases:              []SimCaseResult{},
		GeneratedAt:       time.Now().Format(time.RFC3339),
	}

	for _, req := range requests {
		result, err := s.SimulateRequest(req)
		if err != nil {
			result = &SimCaseResult{
				CaseID:    req.CaseID,
				Allowed:   false,
				Timestamp: time.Now().Format(time.RFC3339),
			}
		}
		report.Cases = append(report.Cases, *result)
		report.TotalCases++

		if result.Allowed {
			report.AllowedCases++
		} else {
			report.BlockedCases++
			for _, reason := range result.BlockingReasons {
				report.BlockReasonDist[reason]++
			}
			for _, ruleID := range result.BlockingRules {
				report.BlockingRulesDist[ruleID]++
			}
		}
	}

	if report.TotalCases > 0 {
		report.BlockRate = float64(report.BlockedCases) / float64(report.TotalCases)
	}

	return report
}

// GetBlockingRules 返回触发的规则列表（去重）
func (s *Simulator) GetBlockingRules(results []SimCaseResult) []string {
	seen := make(map[string]bool)
	var rules []string
	for _, r := range results {
		for _, ruleID := range r.BlockingRules {
			if !seen[ruleID] {
				seen[ruleID] = true
				rules = append(rules, ruleID)
			}
		}
	}
	return rules
}

// GenerateSimulationReport 生成人类可读仿真报告
func (s *Simulator) GenerateSimulationReport(r *SimReport) string {
	var sb strings.Builder
	sb.WriteString("=== 规则仿真报告 ===\n\n")
	sb.WriteString(fmt.Sprintf("总病例数: %d\n", r.TotalCases))
	if r.TotalCases > 0 {
		sb.WriteString(fmt.Sprintf("通过数: %d (%.1f%%)\n",
			r.AllowedCases, float64(r.AllowedCases)/float64(r.TotalCases)*100))
		sb.WriteString(fmt.Sprintf("拦截数: %d (%.1f%%)\n",
			r.BlockedCases, float64(r.BlockedCases)/float64(r.TotalCases)*100))
		sb.WriteString(fmt.Sprintf("拦截率: %.2f%%\n\n", r.BlockRate*100))
	} else {
		sb.WriteString("通过数: 0\n拦截数: 0\n拦截率: 0%%\n\n")
	}

	if len(r.BlockReasonDist) > 0 {
		sb.WriteString("--- 拦截原因分布 ---\n")
		for reason, count := range r.BlockReasonDist {
			sb.WriteString(fmt.Sprintf("  %s: %d次\n", reason, count))
		}
		sb.WriteString("\n")
	}

	if len(r.BlockingRulesDist) > 0 {
		sb.WriteString("--- 触发规则分布 ---\n")
		for ruleID, count := range r.BlockingRulesDist {
			sb.WriteString(fmt.Sprintf("  %s: %d次\n", ruleID, count))
		}
		sb.WriteString("\n")
	}

	sb.WriteString(fmt.Sprintf("生成时间: %s\n", r.GeneratedAt))
	return sb.String()
}

// LoadHistoricalDataFromCSV 从 CSV 文件加载历史数据
func (s *Simulator) LoadHistoricalDataFromCSV(reader io.Reader) ([]*SimCaseRequest, error) {
	csvReader := csv.NewReader(reader)

	// 跳过表头
	_, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	var requests []*SimCaseRequest
	lineNum := 1

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV line %d: %w", lineNum+1, err)
		}
		lineNum++

		if len(record) < 5 {
			continue
		}

		var age int
		fmt.Sscanf(record[3], "%d", &age)

		req := &SimCaseRequest{
			CaseID:        record[0],
			DrugCode:      record[1],
			DiagnosisCode: record[2],
			PatientAge:    age,
			PatientGender: record[4],
			ProvinceCode:  "",
		}
		if len(record) >= 6 {
			req.ProvinceCode = record[5]
		}

		requests = append(requests, req)
	}

	return requests, nil
}

// SimulateFromCSV 从 CSV 数据执行仿真
func (s *Simulator) SimulateFromCSV(csvData io.Reader) (*SimReport, error) {
	requests, err := s.LoadHistoricalDataFromCSV(csvData)
	if err != nil {
		return nil, err
	}
	return s.BatchSimulate(requests), nil
}

// uniqueStrings 去重辅助函数
func uniqueStrings(list []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}