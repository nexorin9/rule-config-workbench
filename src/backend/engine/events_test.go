package engine

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestRuleChangedEvent_Struct(t *testing.T) {
	event := RuleChangedEvent{
		EventType: "created",
		RuleID:    "rule-001",
		Operator:  "admin",
		Timestamp: time.Now(),
		Details:   map[string]interface{}{"rule_name": "测试规则"},
	}

	if event.EventType != "created" {
		t.Errorf("expected EventType 'created', got '%s'", event.EventType)
	}
	if event.RuleID != "rule-001" {
		t.Errorf("expected RuleID 'rule-001', got '%s'", event.RuleID)
	}
	if event.Operator != "admin" {
		t.Errorf("expected Operator 'admin', got '%s'", event.Operator)
	}
	if event.Details["rule_name"] != "测试规则" {
		t.Errorf("expected Details['rule_name'] '测试规则', got '%v'", event.Details["rule_name"])
	}
}

func TestInMemoryEventBus_PublishSubscribe(t *testing.T) {
	bus := NewInMemoryEventBus()
	var wg sync.WaitGroup
	wg.Add(1)

	eventReceived := false
	handler := func(event RuleChangedEvent) {
		eventReceived = true
		if event.EventType != "updated" {
			t.Errorf("expected EventType 'updated', got '%s'", event.EventType)
		}
		wg.Done()
	}

	unsubscribe, err := bus.Subscribe(handler)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	defer unsubscribe()

	err = bus.Publish(RuleChangedEvent{
		EventType: "updated",
		RuleID:    "rule-002",
		Operator:  "test",
		Timestamp: time.Now(),
		Details:   nil,
	})
	if err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	wg.Wait()
	if !eventReceived {
		t.Error("event was not received by handler")
	}
}

func TestInMemoryEventBus_Unsubscribe(t *testing.T) {
	bus := NewInMemoryEventBus()
	callCount := 0
	var mu sync.Mutex

	handler := func(event RuleChangedEvent) {
		mu.Lock()
		callCount++
		mu.Unlock()
	}

	unsubscribe, err := bus.Subscribe(handler)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	bus.Publish(RuleChangedEvent{EventType: "test", RuleID: "1", Operator: "test", Timestamp: time.Now()})

	unsubscribe()

	bus.Publish(RuleChangedEvent{EventType: "test2", RuleID: "2", Operator: "test", Timestamp: time.Now()})

	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	if callCount != 1 {
		t.Errorf("expected callCount 1 after unsubscribe, got %d", callCount)
	}
	mu.Unlock()
}

func TestInMemoryEventBus_MultipleSubscribers(t *testing.T) {
	bus := NewInMemoryEventBus()
	var wg sync.WaitGroup
	wg.Add(3)

	callCount := 0
	var mu sync.Mutex

	for i := 0; i < 3; i++ {
		handler := func(event RuleChangedEvent) {
			mu.Lock()
			callCount++
			mu.Unlock()
			wg.Done()
		}
		_, err := bus.Subscribe(handler)
		if err != nil {
			t.Fatalf("Subscribe failed: %v", err)
		}
	}

	bus.Publish(RuleChangedEvent{EventType: "multi", RuleID: "rule-003", Operator: "test", Timestamp: time.Now()})

	wg.Wait()

	mu.Lock()
	if callCount != 3 {
		t.Errorf("expected callCount 3, got %d", callCount)
	}
	mu.Unlock()
}

func TestInMemoryEventBus_PublishWithChannel(t *testing.T) {
	bus := NewInMemoryEventBus()
	ch := make(chan RuleChangedEvent, 1)

	event := RuleChangedEvent{
		EventType: "webhook",
		RuleID:    "rule-004",
		Operator:  "webhook-test",
		Timestamp: time.Now(),
		Details:   map[string]interface{}{"url": "https://example.com/webhook"},
	}

	err := bus.PublishWithChannel(event, ch)
	if err != nil {
		t.Fatalf("PublishWithChannel failed: %v", err)
	}

	select {
	case received := <-ch:
		if received.EventType != "webhook" {
			t.Errorf("expected EventType 'webhook', got '%s'", received.EventType)
		}
		if received.RuleID != "rule-004" {
			t.Errorf("expected RuleID 'rule-004', got '%s'", received.RuleID)
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for event on channel")
	}
}

func TestPublishRuleChanged(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)

	handler := func(event RuleChangedEvent) {
		if event.EventType != "deleted" {
			t.Errorf("expected EventType 'deleted', got '%s'", event.EventType)
		}
		if event.RuleID != "rule-005" {
			t.Errorf("expected RuleID 'rule-005', got '%s'", event.RuleID)
		}
		wg.Done()
	}

	unsubscribe, err := SubscribeRuleChanged(handler)
	if err != nil {
		t.Fatalf("SubscribeRuleChanged failed: %v", err)
	}
	defer unsubscribe()

	err = PublishRuleChanged("deleted", "rule-005", "operator-1", map[string]interface{}{"reason": "test"})
	if err != nil {
		t.Fatalf("PublishRuleChanged failed: %v", err)
	}

	wg.Wait()
}

func TestGlobalEventBus_Concurrent(t *testing.T) {
	bus := NewInMemoryEventBus()
	var wg sync.WaitGroup
	callCount := 0
	var mu sync.Mutex

	handler := func(event RuleChangedEvent) {
		mu.Lock()
		callCount++
		mu.Unlock()
	}

	_, err := bus.Subscribe(handler)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			bus.Publish(RuleChangedEvent{
				EventType: "concurrent",
				RuleID:    fmt.Sprintf("rule-%d", idx),
				Operator:  "concurrent-test",
				Timestamp: time.Now(),
			})
		}(i)
	}

	wg.Wait()
	time.Sleep(200 * time.Millisecond)

	mu.Lock()
	if callCount != 100 {
		t.Errorf("expected callCount 100, got %d", callCount)
	}
	mu.Unlock()
}