// Package eventbusdispatchergotask 提供基于 gotask 工作池的事件分发器实现。
package eventbusdispatchergotask

import (
	"context"

	"github.com/kordar/eventbus"
	"github.com/kordar/gotask"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var _ eventbus.Dispatcher = TaskQueueDispatcher{}

// TaskQueueDispatcher 基于 gotask 工作池的事件分发器。
// 如果 handle 为 nil 则降级为 GoroutineDispatcher。
type TaskQueueDispatcher struct {
	Handle *gotask.TaskHandle
}

func (d TaskQueueDispatcher) Dispatch(event eventbus.Event, handlers []eventbus.Handler) {
	if d.Handle == nil {
		eventbus.GoroutineDispatcher{}.Dispatch(event, handlers)
		return
	}
	enqueueCounter.Add(context.Background(), 1,
		metric.WithAttributes(attribute.String("event_id", event.Id)),
	)
	d.Handle.SendToTaskQueue(&EventBody{
		Event:    event,
		Handlers: handlers,
	})
}
