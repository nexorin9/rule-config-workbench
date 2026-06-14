package engine

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"sort"
	"sync"
	"time"
)

// ProfileRecord represents a single timing record.
type ProfileRecord struct {
	Operation   string
	Duration    time.Duration
	Timestamp   time.Time
	CallDepth   int
	AllocBytes  int64
	GoroutineID int
}

// Hotspot represents a performance hotspot function.
type Hotspot struct {
	FunctionName string
	TotalCalls   int64
	TotalDuration time.Duration
	AvgDuration  time.Duration
	MinDuration  time.Duration
	MaxDuration  time.Duration
}

// ProfileReport contains the full profiling report.
type ProfileReport struct {
	GeneratedAt      time.Time
	TotalDuration    time.Duration
	Records          []ProfileRecord
	Hotspots         []Hotspot
	CycleDetectionTotal   time.Duration
	ConflictDetectionTotal time.Duration
	ExplainGenerationTotal time.Duration
}

// Profiler is the performance profiling tool for the rule engine.
type Profiler struct {
	mu                  sync.Mutex
	records             []ProfileRecord
	activeScopes        map[string]time.Time
	scopeStack          []string
	cpuProfileFile      string
	memProfileFile      string
	traceFile           string
	cycleDetectionTime  time.Duration
	conflictDetectionTime time.Duration
	explainTime         time.Duration
	cycleCalls          int64
	conflictCalls       int64
	explainCalls        int64
}

// NewProfiler creates a new Profiler instance.
func NewProfiler() *Profiler {
	return &Profiler{
		records:      make([]ProfileRecord, 0, 256),
		activeScopes: make(map[string]time.Time),
		scopeStack:   make([]string, 0, 16),
	}
}

// StartProfile begins CPU profiling, optionally writing to a file.
func (p *Profiler) StartProfile(cpuProfileFile string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if cpuProfileFile != "" {
		f, err := os.Create(cpuProfileFile)
		if err != nil {
			return fmt.Errorf("failed to create CPU profile file: %w", err)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			f.Close()
			return fmt.Errorf("failed to start CPU profile: %w", err)
		}
		p.cpuProfileFile = cpuProfileFile
	}
	return nil
}

// EndProfile stops CPU profiling and writes the profile file.
func (p *Profiler) EndProfile() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.cpuProfileFile != "" {
		pprof.StopCPUProfile()
		p.cpuProfileFile = ""
	}
	return nil
}

// StartScope marks the beginning of a profiled scope.
func (p *Profiler) StartScope(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.activeScopes[name] = time.Now()
	p.scopeStack = append(p.scopeStack, name)
}

// EndScope marks the end of a profiled scope and records the duration.
func (p *Profiler) EndScope(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	start, ok := p.activeScopes[name]
	if !ok {
		return
	}
	delete(p.activeScopes, name)

	// Pop scope stack
	if len(p.scopeStack) > 0 && p.scopeStack[len(p.scopeStack)-1] == name {
		p.scopeStack = p.scopeStack[:len(p.scopeStack)-1]
	}

	duration := time.Since(start)
	depth := len(p.scopeStack)

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	record := ProfileRecord{
		Operation:  name,
		Duration:   duration,
		Timestamp:  start,
		CallDepth:  depth,
		AllocBytes: int64(memStats.Alloc),
	}
	p.records = append(p.records, record)
}

// StartTrace begins a execution trace.
func (p *Profiler) StartTrace(traceFile string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	f, err := os.Create(traceFile)
	if err != nil {
		return fmt.Errorf("failed to create trace file: %w", err)
	}
	if err := trace.Start(f); err != nil {
		f.Close()
		return fmt.Errorf("failed to start trace: %w", err)
	}
	p.traceFile = traceFile
	return nil
}

// EndTrace stops the execution trace.
func (p *Profiler) EndTrace() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.traceFile != "" {
		trace.Stop()
		p.traceFile = ""
	}
	return nil
}

// RecordCycleDetectionTime records the time spent in cycle detection.
func (p *Profiler) RecordCycleDetectionTime(d time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.cycleDetectionTime += d
	p.cycleCalls++
}

// RecordConflictDetectionTime records the time spent in conflict detection.
func (p *Profiler) RecordConflictDetectionTime(d time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.conflictDetectionTime += d
	p.conflictCalls++
}

// RecordExplainTime records the time spent in explain generation.
func (p *Profiler) RecordExplainTime(d time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.explainTime += d
	p.explainCalls++
}

// GetHotspots identifies performance hotspot functions.
func (p *Profiler) GetHotspots() []Hotspot {
	p.mu.Lock()
	defer p.mu.Unlock()

	opStats := make(map[string]*struct {
		totalCalls int64
		totalDur   time.Duration
		minDur    time.Duration
		maxDur    time.Duration
	})

	for _, rec := range p.records {
		stat, ok := opStats[rec.Operation]
		if !ok {
			stat = &struct {
				totalCalls int64
				totalDur  time.Duration
				minDur   time.Duration
				maxDur   time.Duration
			}{
				minDur: rec.Duration,
				maxDur: rec.Duration,
			}
			opStats[rec.Operation] = stat
		}
		stat.totalCalls++
		stat.totalDur += rec.Duration
		if rec.Duration < stat.minDur {
			stat.minDur = rec.Duration
		}
		if rec.Duration > stat.maxDur {
			stat.maxDur = rec.Duration
		}
	}

	hotspots := make([]Hotspot, 0, len(opStats))
	for name, stat := range opStats {
		avg := time.Duration(0)
		if stat.totalCalls > 0 {
			avg = stat.totalDur / time.Duration(stat.totalCalls)
		}
		hotspots = append(hotspots, Hotspot{
			FunctionName: name,
			TotalCalls:   stat.totalCalls,
			TotalDuration: stat.totalDur,
			AvgDuration:  avg,
			MinDuration:  stat.minDur,
			MaxDuration:  stat.maxDur,
		})
	}

	sort.Slice(hotspots, func(i, j int) bool {
		return hotspots[i].TotalDuration > hotspots[j].TotalDuration
	})

	return hotspots
}

// GenerateProfileReport generates a full profiling report.
func (p *Profiler) GenerateProfileReport() *ProfileReport {
	p.mu.Lock()
	defer p.mu.Unlock()

	totalDur := time.Duration(0)
	for _, rec := range p.records {
		totalDur += rec.Duration
	}

	return &ProfileReport{
		GeneratedAt:              time.Now(),
		TotalDuration:            totalDur,
		Records:                  p.records,
		Hotspots:                 p.getHotspotsUnlocked(),
		CycleDetectionTotal:      p.cycleDetectionTime,
		ConflictDetectionTotal:   p.conflictDetectionTime,
		ExplainGenerationTotal:    p.explainTime,
	}
}

// getHotspotsUnlocked must be called with p.mu held.
func (p *Profiler) getHotspotsUnlocked() []Hotspot {
	opStats := make(map[string]*struct {
		totalCalls int64
		totalDur  time.Duration
		minDur   time.Duration
		maxDur   time.Duration
	})

	for _, rec := range p.records {
		stat, ok := opStats[rec.Operation]
		if !ok {
			stat = &struct {
				totalCalls int64
				totalDur  time.Duration
				minDur   time.Duration
				maxDur   time.Duration
			}{
				minDur: rec.Duration,
				maxDur: rec.Duration,
			}
			opStats[rec.Operation] = stat
		}
		stat.totalCalls++
		stat.totalDur += rec.Duration
		if rec.Duration < stat.minDur {
			stat.minDur = rec.Duration
		}
		if rec.Duration > stat.maxDur {
			stat.maxDur = rec.Duration
		}
	}

	hotspots := make([]Hotspot, 0, len(opStats))
	for name, stat := range opStats {
		avg := time.Duration(0)
		if stat.totalCalls > 0 {
			avg = stat.totalDur / time.Duration(stat.totalCalls)
		}
		hotspots = append(hotspots, Hotspot{
			FunctionName: name,
			TotalCalls:   stat.totalCalls,
			TotalDuration: stat.totalDur,
			AvgDuration:  avg,
			MinDuration:  stat.minDur,
			MaxDuration:  stat.maxDur,
		})
	}

	sort.Slice(hotspots, func(i, j int) bool {
		return hotspots[i].TotalDuration > hotspots[j].TotalDuration
	})

	return hotspots
}

// WriteMemProfile writes a memory profile to the specified file.
func (p *Profiler) WriteMemProfile(memProfileFile string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	f, err := os.Create(memProfileFile)
	if err != nil {
		return fmt.Errorf("failed to create mem profile file: %w", err)
	}
	defer f.Close()

	runtime.GC()
	if err := pprof.WriteHeapProfile(f); err != nil {
		return fmt.Errorf("failed to write heap profile: %w", err)
	}
	p.memProfileFile = memProfileFile
	return nil
}