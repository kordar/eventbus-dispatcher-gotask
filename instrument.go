package eventbusdispatchergotask

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

const instrumentScope = "eventbus-dispatcher-gotask"

var (
	enqueueCounter metric.Int64Counter
	processCounter metric.Int64Counter
	panicCounter   metric.Int64Counter
)

func init() {
	meter := otel.Meter(instrumentScope)

	enqueueCounter, _ = meter.Int64Counter(
		"eventbus_workqueue_enqueue_total",
		metric.WithDescription("事件入队总数"),
	)
	processCounter, _ = meter.Int64Counter(
		"eventbus_workqueue_process_total",
		metric.WithDescription("工作池处理任务总数"),
	)
	panicCounter, _ = meter.Int64Counter(
		"eventbus_workqueue_handler_panics_total",
		metric.WithDescription("工作池内 handler panic 次数"),
	)
}
