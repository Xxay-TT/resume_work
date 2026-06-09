package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

const historyLimit = 100

type EventEnvelope struct {
	Event  string          `json:"event"`
	TaskID string          `json:"taskId"`
	Data   json.RawMessage `json:"data,omitempty"`
}

type Broker struct {
	redis *redis.Client
}

func NewBroker(redisClient *redis.Client) *Broker {
	return &Broker{redis: redisClient}
}

func (b *Broker) Publish(ctx context.Context, taskID, event string, data any) {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		dataJSON, _ = json.Marshal(map[string]string{"marshalError": err.Error()})
	}
	envelope := EventEnvelope{
		Event:  event,
		TaskID: taskID,
		Data:   dataJSON,
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		return
	}

	historyKey := historyKey(taskID)
	channel := channelName(taskID)
	pipe := b.redis.Pipeline()
	pipe.RPush(ctx, historyKey, payload)
	pipe.LTrim(ctx, historyKey, -historyLimit, -1)
	pipe.Expire(ctx, historyKey, 24*time.Hour)
	pipe.Publish(ctx, channel, payload)
	_, _ = pipe.Exec(ctx)
}

func (b *Broker) History(ctx context.Context, taskID string) ([]EventEnvelope, error) {
	values, err := b.redis.LRange(ctx, historyKey(taskID), 0, -1).Result()
	if err != nil {
		return nil, err
	}
	events := make([]EventEnvelope, 0, len(values))
	for _, value := range values {
		var event EventEnvelope
		if err := json.Unmarshal([]byte(value), &event); err == nil {
			events = append(events, event)
		}
	}
	return events, nil
}

func (b *Broker) Subscribe(ctx context.Context, taskID string) *redis.PubSub {
	return b.redis.Subscribe(ctx, channelName(taskID))
}

func WriteHeaders(w http.ResponseWriter) {
	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no")
}

func WriteEvent(w http.ResponseWriter, event EventEnvelope) error {
	if event.Event != "" {
		if _, err := fmt.Fprintf(w, "event: %s\n", event.Event); err != nil {
			return err
		}
	}
	data := event.Data
	if len(data) == 0 {
		data = []byte("{}")
	}
	if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
		return err
	}
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
	return nil
}

func channelName(taskID string) string {
	return "analysis:" + taskID + ":events"
}

func historyKey(taskID string) string {
	return "analysis:" + taskID + ":history"
}
