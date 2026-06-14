package engine

import (
	"fmt"
	"sync"
	"time"
)

// RuleChangedEvent 规则变更事件
type RuleChangedEvent struct {
	EventType string                 `json:"event_type"` // created/updated/deleted/exported/imported
	RuleID    string                 `json:"rule_id"`
	Operator  string                 `json:"operator"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details"`
}

// EventBus 事件总线接口（支持内存实现，可扩展为 Kafka/RabbitMQ）
type EventBus interface {
	Publish(event RuleChangedEvent) error
	Subscribe(handler func(RuleChangedEvent)) (unsubscribe func(), err error)
	PublishWithChannel(event RuleChangedEvent, ch chan<- RuleChangedEvent) error
}

// subscription 订阅记录
type subscription struct {
	id     int
	handler func(RuleChangedEvent)
}

// InMemoryEventBus 内存事件总线实现
type InMemoryEventBus struct {
	mu           sync.RWMutex
	subscriptions []subscription
	nextID       int
}

// NewInMemoryEventBus 创建内存事件总线
func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		subscriptions: make([]subscription, 0),
	}
}

// Publish 发布事件到所有订阅者
func (bus *InMemoryEventBus) Publish(event RuleChangedEvent) error {
	bus.mu.RLock()
	defer bus.mu.RUnlock()

	for _, sub := range bus.subscriptions {
		go sub.handler(event) // 异步分发，避免阻塞发布者
	}
	return nil
}

// Subscribe 订阅事件，返回取消订阅函数
func (bus *InMemoryEventBus) Subscribe(handler func(RuleChangedEvent)) (unsubscribe func(), err error) {
	bus.mu.Lock()
	defer bus.mu.Unlock()

	bus.nextID++
	id := bus.nextID
	bus.subscriptions = append(bus.subscriptions, subscription{id: id, handler: handler})

	unsubscribe = func() {
		bus.mu.Lock()
		defer bus.mu.Unlock()
		for i, sub := range bus.subscriptions {
			if sub.id == id {
				bus.subscriptions = append(bus.subscriptions[:i], bus.subscriptions[i+1:]...)
				break
			}
		}
	}
	return unsubscribe, nil
}

// PublishWithChannel 通过指定 channel 发布事件（用于 Webhook 等场景）
func (bus *InMemoryEventBus) PublishWithChannel(event RuleChangedEvent, ch chan<- RuleChangedEvent) error {
	select {
	case ch <- event:
		return nil
	default:
		return fmt.Errorf("channel is full or blocked")
	}
}

// GlobalEventBus 全局事件总线实例
var GlobalEventBus = NewInMemoryEventBus()

// PublishRuleChanged 发布规则变更事件
func PublishRuleChanged(eventType, ruleID, operator string, details map[string]interface{}) error {
	event := RuleChangedEvent{
		EventType: eventType,
		RuleID:    ruleID,
		Operator:  operator,
		Timestamp: time.Now(),
		Details:   details,
	}
	return GlobalEventBus.Publish(event)
}

// SubscribeRuleChanged 订阅规则变更事件
func SubscribeRuleChanged(handler func(RuleChangedEvent)) (unsubscribe func(), err error) {
	return GlobalEventBus.Subscribe(handler)
}