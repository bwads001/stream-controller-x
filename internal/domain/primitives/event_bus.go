package primitives

import (
	"sync"
)

// SimpleEventBus is a basic in-memory event bus implementation
type SimpleEventBus struct {
	handlers map[string][]EventHandler
	mutex    sync.RWMutex
}

// NewEventBus creates a new event bus
func NewEventBus() *SimpleEventBus {
	return &SimpleEventBus{
		handlers: make(map[string][]EventHandler),
	}
}

// Publish publishes an event to all subscribed handlers
func (bus *SimpleEventBus) Publish(event DomainEvent) {
	bus.mutex.RLock()
	handlers := bus.handlers[event.Type()]
	bus.mutex.RUnlock()

	// Call all handlers for this event type
	for _, handler := range handlers {
		// Execute handler in a separate goroutine to prevent blocking
		go func(h EventHandler) {
			defer func() {
				if r := recover(); r != nil {
					// Log panic but don't crash the application
					// In a production system, this would use proper logging
				}
			}()
			h(event)
		}(handler)
	}
}

// Subscribe adds a handler for a specific event type
func (bus *SimpleEventBus) Subscribe(eventType string, handler EventHandler) {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
}

// Unsubscribe removes a handler for a specific event type
func (bus *SimpleEventBus) Unsubscribe(eventType string, handler EventHandler) {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	handlers := bus.handlers[eventType]
	for i, h := range handlers {
		// Compare function pointers - this is a limitation of Go
		// In practice, you might want to use a more sophisticated approach
		// such as handler IDs or interfaces
		if &h == &handler {
			// Remove handler by swapping with last element and truncating
			handlers[i] = handlers[len(handlers)-1]
			bus.handlers[eventType] = handlers[:len(handlers)-1]
			break
		}
	}
}

// GetSubscriberCount returns the number of subscribers for an event type
func (bus *SimpleEventBus) GetSubscriberCount(eventType string) int {
	bus.mutex.RLock()
	defer bus.mutex.RUnlock()
	return len(bus.handlers[eventType])
}

// Clear removes all handlers (useful for testing)
func (bus *SimpleEventBus) Clear() {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()
	bus.handlers = make(map[string][]EventHandler)
}

// GetEventTypes returns all event types that have subscribers
func (bus *SimpleEventBus) GetEventTypes() []string {
	bus.mutex.RLock()
	defer bus.mutex.RUnlock()

	types := make([]string, 0, len(bus.handlers))
	for eventType := range bus.handlers {
		types = append(types, eventType)
	}
	return types
}

// AsyncEventBus is an event bus that processes events asynchronously
type AsyncEventBus struct {
	*SimpleEventBus
	eventChan chan DomainEvent
	stopChan  chan struct{}
	wg        sync.WaitGroup
}

// NewAsyncEventBus creates a new asynchronous event bus
func NewAsyncEventBus(bufferSize int) *AsyncEventBus {
	bus := &AsyncEventBus{
		SimpleEventBus: NewEventBus(),
		eventChan:      make(chan DomainEvent, bufferSize),
		stopChan:       make(chan struct{}),
	}

	// Start event processing goroutine
	bus.wg.Add(1)
	go bus.processEvents()

	return bus
}

// Publish queues an event for asynchronous processing
func (bus *AsyncEventBus) Publish(event DomainEvent) {
	select {
	case bus.eventChan <- event:
		// Event queued successfully
	case <-bus.stopChan:
		// Bus is shutting down
	default:
		// Channel full - could implement backpressure handling here
		// For now, just drop the event
	}
}

// Stop shuts down the async event bus
func (bus *AsyncEventBus) Stop() {
	close(bus.stopChan)
	bus.wg.Wait()
}

// processEvents handles events from the queue
func (bus *AsyncEventBus) processEvents() {
	defer bus.wg.Done()

	for {
		select {
		case event := <-bus.eventChan:
			bus.SimpleEventBus.Publish(event)
		case <-bus.stopChan:
			// Process remaining events in queue
			for {
				select {
				case event := <-bus.eventChan:
					bus.SimpleEventBus.Publish(event)
				default:
					return
				}
			}
		}
	}
}

// LoggingEventBus wraps another event bus and logs all events
type LoggingEventBus struct {
	wrapped EventBus
	logger  func(event DomainEvent) // Simple logger function
}

// NewLoggingEventBus creates a new logging event bus wrapper
func NewLoggingEventBus(wrapped EventBus, logger func(event DomainEvent)) *LoggingEventBus {
	return &LoggingEventBus{
		wrapped: wrapped,
		logger:  logger,
	}
}

// Publish logs the event and forwards to wrapped bus
func (bus *LoggingEventBus) Publish(event DomainEvent) {
	if bus.logger != nil {
		bus.logger(event)
	}
	bus.wrapped.Publish(event)
}

// Subscribe forwards to wrapped bus
func (bus *LoggingEventBus) Subscribe(eventType string, handler EventHandler) {
	bus.wrapped.Subscribe(eventType, handler)
}

// Unsubscribe forwards to wrapped bus
func (bus *LoggingEventBus) Unsubscribe(eventType string, handler EventHandler) {
	bus.wrapped.Unsubscribe(eventType, handler)
}