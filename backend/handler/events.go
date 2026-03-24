package handler

import (
	"io"

	"taskflow/sse"

	"github.com/gin-gonic/gin"
)

type EventsHandler struct {
	broad *sse.Broadcaster
}

func NewEventsHandler(broad *sse.Broadcaster) *EventsHandler {
	return &EventsHandler{broad: broad}
}

func (h *EventsHandler) SSE(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	ch := h.broad.Register()
	defer h.broad.Unregister(ch)

	c.Stream(func(w io.Writer) bool {
		select {
		case data, ok := <-ch:
			if !ok {
				return false
			}
			_, _ = w.Write(data)
			c.Writer.Flush()
			return true
		case <-c.Request.Context().Done():
			return false
		}
	})
}
