package httpx

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"pjj/internal/platform/clock"
	"pjj/internal/platform/config"
)

type Stream struct {
	w          http.ResponseWriter
	controller *http.ResponseController
	clock      clock.Clock
}

func OpenStream(w http.ResponseWriter, clk clock.Clock) (*Stream, error) {
	controller := http.NewResponseController(w)
	if err := controller.SetWriteDeadline(time.Time{}); err != nil {
		return nil, err
	}
	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-store")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	stream := &Stream{w: w, controller: controller, clock: clk}
	if err := stream.Send("time", map[string]string{"server_now": clk.Now().Format(time.RFC3339Nano)}); err != nil {
		return nil, err
	}
	return stream, nil
}

func (s *Stream) Send(event string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, raw); err != nil {
		return err
	}
	return s.controller.Flush()
}

func (s *Stream) Heartbeat() error {
	return s.Send("time", map[string]string{"server_now": s.clock.Now().Format(time.RFC3339Nano)})
}

func HeartbeatTicker() *time.Ticker {
	return time.NewTicker(config.SSEHeartbeat)
}
