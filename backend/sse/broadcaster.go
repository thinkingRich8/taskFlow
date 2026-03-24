package sse

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type EventType string

const (
	EventTaskCreated EventType = "task_created"
	EventTaskUpdated EventType = "task_updated"
	EventTaskDeleted EventType = "task_deleted"
	EventPing        EventType = "ping"
)

type Broadcaster struct {
	mu       sync.RWMutex
	clients  map[chan []byte]struct{}
	register chan chan []byte
	unreg    chan chan []byte
}

func NewBroadcaster() *Broadcaster {
	b := &Broadcaster{
		clients:  make(map[chan []byte]struct{}),
		register: make(chan chan []byte, 10),
		unreg:    make(chan chan []byte, 10),
	}
	go b.run()
	return b
}

func (b *Broadcaster) run() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case ch := <-b.register:
			b.mu.Lock()
			b.clients[ch] = struct{}{}
			b.mu.Unlock()
		case ch := <-b.unreg:
			b.mu.Lock()
			delete(b.clients, ch)
			b.mu.Unlock()
			close(ch)
		case <-ticker.C:
			b.broadcastPing()
		}
	}
}

func (b *Broadcaster) broadcastPing() {
	data, _ := json.Marshal(map[string]string{"time": time.Now().Format(time.RFC3339)})
	msg := formatSSE(EventPing, data)
	b.mu.RLock()
	for ch := range b.clients {
		select {
		case ch <- msg:
		default:
		}
	}
	b.mu.RUnlock()
}

func (b *Broadcaster) Register() chan []byte {
	ch := make(chan []byte, 100)
	b.register <- ch
	return ch
}

func (b *Broadcaster) Unregister(ch chan []byte) {
	b.unreg <- ch
}

func (b *Broadcaster) BroadcastEvent(event EventType, data interface{}) {
	body, _ := json.Marshal(data)
	msg := formatSSE(event, body)
	b.mu.RLock()
	for ch := range b.clients {
		select {
		case ch <- msg:
		default:
		}
	}
	b.mu.RUnlock()
}

func formatSSE(event EventType, data []byte) []byte {
	return []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, string(data)))
}
