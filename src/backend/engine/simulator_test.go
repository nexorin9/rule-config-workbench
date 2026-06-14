package engine

import (
	"strings"
	"testing"
	"time"
)

func TestNewSimulator(t *testing.T) {
	s := NewSimulator()
	if s == nil {
		t.Fatal("NewSimulator returned nil")
	}
	if s.RulePackage != nil {
		t.Error("expected nil RulePackage")
	}
}

func TestSimulator_LoadRulePackage_NilPackage(t *testing.T) {
	s := NewSimulator()
	err := s.LoadRulePackage(nil)
	if err == nil {
		t.Fatal("expected error for nil package")
	}
}

func TestSimulator_SimulateRequest_NilRequest(t *testing.T) {
	s := NewSimulator()
	_, err := s.SimulateRequest(nil)
	if err == nil {
		t.Fatal("expected error for nil request")
	}
}

func TestSimulator_SimulateRequest_NoMatchingRules(t *testing.T) {
	s := NewSimulator()
	// no rules registered, so FindMatchingRules returns empty

	req := &SimCaseRequest{
		CaseID:        "CASE001",
		DrugCode:      "D001",
		DiagnosisCode: "J00",
		PatientAge:    45,
		PatientGender: "男",
	}
	result, err := s.SimulateRequest(req)
	if err != nil {
		t.Fatalf("SimulateRequest failed: %v", err)
	}
	if !result.Allowed {
		t.Error("expected allowed=true when no rules match")
	}
	if result.CaseID != "CASE001" {
		t.Errorf("CaseID mismatch: got %s", result.CaseID)
	}
	if result.Timestamp == "" {
		t.Error("Timestamp should be set")
	}
}

func TestSimulator_BatchSimulate(t *testing.T) {
	s := NewSimulator()

	requests := []*SimCaseRequest{
		{CaseID: "C1", DrugCode: "D001", DiagnosisCode: "J00", PatientAge: 30, PatientGender: "男"},
		{CaseID: "C2", DrugCode: "D002", DiagnosisCode: "J01", PatientAge: 50, PatientGender: "女"},
		{CaseID: "C3", DrugCode: "D003", DiagnosisCode: "J02", PatientAge: 70, PatientGender: "男"},
	}

	report := s.BatchSimulate(requests)
	if report == nil {
		t.Fatal("BatchSimulate returned nil")
	}
	if report.TotalCases != 3 {
		t.Errorf("TotalCases: got %d, want 3", report.TotalCases)
	}
	if report.AllowedCases != 3 {
		t.Errorf("AllowedCases: got %d, want 3", report.AllowedCases)
	}
	if report.BlockedCases != 0 {
		t.Errorf("BlockedCases: got %d, want 0", report.BlockedCases)
	}
	if report.BlockRate != 0 {
		t.Errorf("BlockRate: got %f, want 0", report.BlockRate)
	}
	if len(report.Cases) != 3 {
		t.Errorf("Cases length: got %d, want 3", len(report.Cases))
	}
}

func TestSimulator_BatchSimulate_Empty(t *testing.T) {
	s := NewSimulator()

	report := s.BatchSimulate([]*SimCaseRequest{})
	if report == nil {
		t.Fatal("BatchSimulate returned nil")
	}
	if report.TotalCases != 0 {
		t.Error("expected 0 total cases")
	}
	if report.BlockRate != 0 {
		t.Error("expected 0 block rate")
	}
}

func TestSimulator_GetBlockingRules(t *testing.T) {
	s := NewSimulator()
	results := []SimCaseResult{
		{CaseID: "C1", BlockingRules: []string{"R1", "R2"}},
		{CaseID: "C2", BlockingRules: []string{"R2", "R3"}},
		{CaseID: "C3", BlockingRules: []string{"R1"}},
	}

	rules := s.GetBlockingRules(results)
	if len(rules) != 3 {
		t.Errorf("GetBlockingRules length: got %d, want 3", len(rules))
	}
}

func TestSimulator_GetBlockingRules_NoBlocking(t *testing.T) {
	s := NewSimulator()
	results := []SimCaseResult{
		{CaseID: "C1", Allowed: true},
	}
	rules := s.GetBlockingRules(results)
	if len(rules) != 0 {
		t.Errorf("GetBlockingRules length: got %d, want 0", len(rules))
	}
}

func TestSimulator_GenerateSimulationReport(t *testing.T) {
	s := NewSimulator()
	report := &SimReport{
		TotalCases:        100,
		AllowedCases:     80,
		BlockedCases:     20,
		BlockRate:        0.2,
		BlockReasonDist:  map[string]int{"规则冲突": 10, "前提条件不满足": 10},
		BlockingRulesDist: map[string]int{"RULE001": 5, "RULE002": 15},
		Cases:            []SimCaseResult{},
		GeneratedAt:      time.Now().Format(time.RFC3339),
	}

	text := s.GenerateSimulationReport(report)
	if !strings.Contains(text, "总病例数: 100") {
		t.Error("report missing total cases")
	}
	if !strings.Contains(text, "通过数: 80") {
		t.Error("report missing allowed cases")
	}
	if !strings.Contains(text, "拦截数: 20") {
		t.Error("report missing blocked cases")
	}
	if !strings.Contains(text, "拦截率:") {
		t.Error("report missing block rate")
	}
	if !strings.Contains(text, "拦截原因分布") {
		t.Error("report missing block reason dist")
	}
	if !strings.Contains(text, "触发规则分布") {
		t.Error("report missing blocking rules dist")
	}
}

func TestSimulator_GenerateSimulationReport_NoBlocking(t *testing.T) {
	s := NewSimulator()
	report := &SimReport{
		TotalCases:        50,
		AllowedCases:     50,
		BlockedCases:     0,
		BlockRate:        0,
		BlockReasonDist:  map[string]int{},
		BlockingRulesDist: map[string]int{},
		Cases:            []SimCaseResult{},
		GeneratedAt:      time.Now().Format(time.RFC3339),
	}

	text := s.GenerateSimulationReport(report)
	if !strings.Contains(text, "拦截数: 0") {
		t.Error("report should show 0 blocked cases")
	}
}

func TestSimulator_LoadHistoricalDataFromCSV(t *testing.T) {
	csvData := `case_id,drug_code,diagnosis_code,patient_age,patient_gender,province_code
CASE001,D001,J00,30,男,BJ
CASE002,D002,J01,50,女,SH
CASE003,D003,J02,70,男,GD`

	s := NewSimulator()
	requests, err := s.LoadHistoricalDataFromCSV(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("LoadHistoricalDataFromCSV failed: %v", err)
	}
	if len(requests) != 3 {
		t.Errorf("requests count: got %d, want 3", len(requests))
	}

	if requests[0].CaseID != "CASE001" {
		t.Errorf("CaseID[0]: got %s", requests[0].CaseID)
	}
	if requests[0].DrugCode != "D001" {
		t.Errorf("DrugCode[0]: got %s", requests[0].DrugCode)
	}
	if requests[0].PatientAge != 30 {
		t.Errorf("PatientAge[0]: got %d", requests[0].PatientAge)
	}
	if requests[0].PatientGender != "男" {
		t.Errorf("PatientGender[0]: got %s", requests[0].PatientGender)
	}
	if requests[0].ProvinceCode != "BJ" {
		t.Errorf("ProvinceCode[0]: got %s", requests[0].ProvinceCode)
	}
}

func TestSimulator_LoadHistoricalDataFromCSV_Empty(t *testing.T) {
	s := NewSimulator()
	requests, err := s.LoadHistoricalDataFromCSV(strings.NewReader("case_id,drug_code,diagnosis_code,patient_age,patient_gender"))
	if err != nil {
		t.Fatalf("LoadHistoricalDataFromCSV failed: %v", err)
	}
	if len(requests) != 0 {
		t.Errorf("requests count: got %d, want 0", len(requests))
	}
}

func TestSimulator_SimulateFromCSV(t *testing.T) {
	csvData := `case_id,drug_code,diagnosis_code,patient_age,patient_gender,province_code
CASE001,D001,J00,30,男,BJ
CASE002,D002,J01,50,女,SH`

	s := NewSimulator()

	report, err := s.SimulateFromCSV(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("SimulateFromCSV failed: %v", err)
	}
	if report.TotalCases != 2 {
		t.Errorf("TotalCases: got %d, want 2", report.TotalCases)
	}
}

func TestUniqueStrings(t *testing.T) {
	input := []string{"R1", "R2", "R1", "R3", "R2"}
	result := uniqueStrings(input)
	if len(result) != 3 {
		t.Errorf("uniqueStrings length: got %d, want 3", len(result))
	}
}

func TestUniqueStrings_Empty(t *testing.T) {
	input := []string{}
	result := uniqueStrings(input)
	if len(result) != 0 {
		t.Errorf("uniqueStrings length: got %d, want 0", len(result))
	}
}

func TestUniqueStrings_AllUnique(t *testing.T) {
	input := []string{"R1", "R2", "R3"}
	result := uniqueStrings(input)
	if len(result) != 3 {
		t.Errorf("uniqueStrings length: got %d, want 3", len(result))
	}
}

func TestUniqueStrings_AllSame(t *testing.T) {
	input := []string{"R1", "R1", "R1"}
	result := uniqueStrings(input)
	if len(result) != 1 {
		t.Errorf("uniqueStrings length: got %d, want 1", len(result))
	}
	if result[0] != "R1" {
		t.Errorf("uniqueStrings[0]: got %s, want R1", result[0])
	}
}