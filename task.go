package eventbusdispatchergotask

import (
	"context"
	"log/slog"

	"github.com/kordar/eventbus"
	"github.com/kordar/gotask"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// EventBody 承载事件与处理器，用于 gotask 工作池。
type EventBody struct {
	Event    eventbus.Event
	Handlers []eventbus.Handler
}

func (e EventBody) TaskId() string {
	return "@eventbus"
}

// EventTask 执行事件派发（gotask 工作池模式）。
type EventTask struct {
	Name string
}

func (e EventTask) Id() string {
	return "@eventbus"
}

func (e EventTask) Execute(body gotask.IBody) {
	processCounter.Add(context.Background(), 1,
		metric.WithAttributes(attribute.String("name", e.Name)),
	)

	defer func() {
		if r := recover(); r != nil {
			panicCounter.Add(context.Background(), 1,
				metric.WithAttributes(attribute.String("name", e.Name)),
			)
			slog.Error("[EventTask] panic recovered", "name", e.Name, "err", r)
		}
	}()

	eventBody, ok := body.(*EventBody)
	if !ok {
		slog.Error("[EventTask] invalid body type", "name", e.Name, "body", body)
		return
	}

	for _, handler := range eventBody.Handlers {
		if handler == nil {
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					panicCounter.Add(context.Background(), 1,
						metric.WithAttributes(attribute.String("name", e.Name)),
					)
					slog.Error("[EventTask] handler panic recovered", "name", e.Name, "err", r)
				}
			}()
			handler(eventBody.Event)
		}()
	}
}
