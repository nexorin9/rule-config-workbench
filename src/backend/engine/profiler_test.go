package engine

import (
	"testing"
	"time"
)

func TestNewProfiler(t *testing.T) {
	p := NewProfiler()
	if p == nil {
		t.Fatal("NewProfiler returned nil")
	}
	if p.records == nil {
		t.Error("records slice is nil")
	}
	if p.activeScopes == nil {
		t.Error("activeScopes map is nil")
	}
}

func TestProfilerScope(t *testing.T) {
	p := NewProfiler()

	p.StartScope("test_operation")
	time.Sleep(10 * time.Millisecond)
	p.EndScope("test_operation")

	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(p.records))
	}
	rec := p.records[0]
	if rec.Operation != "test_operation" {
		t.Errorf("expected operation 'test_operation', got '%s'", rec.Operation)
	}
	if rec.Duration < 5*time.Millisecond {
		t.Errorf("expected duration >= 5ms, got %v", rec.Duration)
	}
}

func TestProfilerNestedScopes(t *testing.T) {
	p := NewProfiler()

	p.StartScope("outer")
	p.StartScope("inner")
	time.Sleep(5 * time.Millisecond)
	p.EndScope("inner")
	time.Sleep(5 * time.Millisecond)
	p.EndScope("outer")

	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(p.records))
	}
	innerRec := p.records[0]
	if innerRec.CallDepth != 1 {
		t.Errorf("expected inner call depth 1, got %d", innerRec.CallDepth)
	}
	outerRec := p.records[1]
	if outerRec.CallDepth != 0 {
		t.Errorf("expected outer call depth 0, got %d", outerRec.CallDepth)
	}
}

func TestProfilerEndScopeUnknown(t *testing.T) {
	p := NewProfiler()
	// Ending an unknown scope should not panic
	p.EndScope("unknown_scope")
}

func TestProfilerRecordCycleDetectionTime(t *testing.T) {
	p := NewProfiler()

	p.RecordCycleDetectionTime(50 * time.Millisecond)
	p.RecordCycleDetectionTime(30 * time.Millisecond)

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cycleDetectionTime != 80*time.Millisecond {
		t.Errorf("expected 80ms total, got %v", p.cycleDetectionTime)
	}
	if p.cycleCalls != 2 {
		t.Errorf("expected 2 calls, got %d", p.cycleCalls)
	}
}

func TestProfilerRecordConflictDetectionTime(t *testing.T) {
	p := NewProfiler()

	p.RecordConflictDetectionTime(100 * time.Millisecond)
	p.RecordConflictDetectionTime(200 * time.Millisecond)

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.conflictDetectionTime != 300*time.Millisecond {
		t.Errorf("expected 300ms total, got %v", p.conflictDetectionTime)
	}
	if p.conflictCalls != 2 {
		t.Errorf("expected 2 calls, got %d", p.conflictCalls)
	}
}

func TestProfilerRecordExplainTime(t *testing.T) {
	p := NewProfiler()

	p.RecordExplainTime(20 * time.Millisecond)
	p.RecordExplainTime(40 * time.Millisecond)

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.explainTime != 60*time.Millisecond {
		t.Errorf("expected 60ms total, got %v", p.explainTime)
	}
	if p.explainCalls != 2 {
		t.Errorf("expected 2 calls, got %d", p.explainCalls)
	}
}

func TestProfilerGetHotspots(t *testing.T) {
	p := NewProfiler()

	for i := 0; i < 5; i++ {
		p.StartScope("fast_op")
		time.Sleep(1 * time.Millisecond)
		p.EndScope("fast_op")
	}
	for i := 0; i < 3; i++ {
		p.StartScope("slow_op")
		time.Sleep(10 * time.Millisecond)
		p.EndScope("slow_op")
	}

	hotspots := p.GetHotspots()
	if len(hotspots) == 0 {
		t.Fatal("expected hotspots, got empty")
	}

	// slow_op should be first since it has the most total duration
	if hotspots[0].FunctionName != "slow_op" {
		t.Errorf("expected first hotspot to be 'slow_op', got '%s'", hotspots[0].FunctionName)
	}
	if hotspots[0].TotalCalls != 3 {
		t.Errorf("expected slow_op 3 calls, got %d", hotspots[0].TotalCalls)
	}
}

func TestProfilerGenerateProfileReport(t *testing.T) {
	p := NewProfiler()

	p.StartScope("op1")
	time.Sleep(5 * time.Millisecond)
	p.EndScope("op1")

	p.StartScope("op2")
	time.Sleep(3 * time.Millisecond)
	p.EndScope("op2")

	p.RecordCycleDetectionTime(100 * time.Millisecond)
	p.RecordConflictDetectionTime(200 * time.Millisecond)
	p.RecordExplainTime(50 * time.Millisecond)

	report := p.GenerateProfileReport()
	if report == nil {
		t.Fatal("GenerateProfileReport returned nil")
	}
	if report.TotalDuration == 0 {
		t.Error("expected non-zero total duration")
	}
	if len(report.Records) != 2 {
		t.Errorf("expected 2 records, got %d", len(report.Records))
	}
	if report.CycleDetectionTotal != 100*time.Millisecond {
		t.Errorf("expected cycle total 100ms, got %v", report.CycleDetectionTotal)
	}
	if report.ConflictDetectionTotal != 200*time.Millisecond {
		t.Errorf("expected conflict total 200ms, got %v", report.ConflictDetectionTotal)
	}
	if report.ExplainGenerationTotal != 50*time.Millisecond {
		t.Errorf("expected explain total 50ms, got %v", report.ExplainGenerationTotal)
	}
	if len(report.Hotspots) == 0 {
		t.Error("expected hotspots in report")
	}
}

func TestProfilerReportTiming(t *testing.T) {
	p := NewProfiler()

	start := time.Now()
	p.StartScope("timed_op")
	time.Sleep(20 * time.Millisecond)
	p.EndScope("timed_op")
	elapsed := time.Since(start)

	report := p.GenerateProfileReport()

	// Find the timed_op record
	var found bool
	for _, rec := range report.Records {
		if rec.Operation == "timed_op" {
			found = true
			if rec.Duration < 15*time.Millisecond {
				t.Errorf("recorded duration %v seems too short vs elapsed %v", rec.Duration, elapsed)
			}
		}
	}
	if !found {
		t.Error("timed_op record not found in report")
	}
}