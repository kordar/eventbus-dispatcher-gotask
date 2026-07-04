# eventbus-dispatcher-gotask

基于 [`gotask`](https://github.com/kordar/gotask) 工作池的 [`eventbus`](../eventbus) `Dispatcher` 实现，将事件派发委托到工作池执行，支持并发度控制和 OTel 指标埋点。

## 安装

```bash
go get github.com/kordar/eventbus-dispatcher-gotask
```

## 快速开始

```go
import (
    "github.com/kordar/eventbus"
    dispatcher "github.com/kordar/eventbus-dispatcher-gotask"
    "github.com/kordar/gotask"
)

func main() {
    // 创建 gotask 工作池
    handle := gotask.NewTaskHandleWithName("events", 3, 10)
    handle.StartWorkerPool()
    handle.AddTask(&dispatcher.EventTask{Name: "events"})

    // 注册到 eventbus 作为命名分发器
    bus := eventbus.NewEventBus(
        eventbus.WithDispatchers(map[string]eventbus.Dispatcher{
            "batch": dispatcher.TaskQueueDispatcher{Handle: handle},
        }),
    )

    bus.On("order.created", func(e eventbus.Event) {
        // 在工作池 goroutine 中执行
        fmt.Println("processing:", e.Payload)
    })

    bus.Emit("order.created", eventbus.Event{
        Id:         "order.created",
        Payload:    map[string]interface{}{"orderId": 1},
        Dispatcher: "batch",
    })
}
```

## 接入方式

### 作为命名分发器

```go
bus := eventbus.NewEventBus(
    eventbus.WithDispatchers(map[string]eventbus.Dispatcher{
        "batch": dispatcher.TaskQueueDispatcher{Handle: handle},
    }),
)
bus.Emit("topic", eventbus.Event{Dispatcher: "batch"})
```

### 通过 Selector 动态路由

```go
bus := eventbus.NewEventBus(
    eventbus.WithSelector(func(topic string, e eventbus.Event) eventbus.Dispatcher {
        if strings.HasPrefix(topic, "batch.") {
            return dispatcher.TaskQueueDispatcher{Handle: handle}
        }
        return nil // 走默认分发器
    }),
)
```

### 作为默认分发器

```go
bus := eventbus.NewEventBus(
    eventbus.WithDispatcher(dispatcher.TaskQueueDispatcher{Handle: handle}),
)
```

## 降级行为

`TaskQueueDispatcher.Handle` 为 `nil` 时自动降级为 `GoroutineDispatcher`，确保事件不会丢失：

```go
// 此写法等同于 GoroutineDispatcher
d := dispatcher.TaskQueueDispatcher{} // Handle 为 nil
d.Dispatch(event, handlers) // → GoroutineDispatcher{}.Dispatch(...)
```

---

## OTel 指标

包初始化时自动注册以下 OTel 指标（scope: `eventbus-dispatcher-gotask`）：

| 指标 | 类型 | 说明 |
|------|------|------|
| `eventbus_workqueue_enqueue_total` | Counter | 事件入队总数 |
| `eventbus_workqueue_process_total` | Counter | 工作池处理任务总数 |
| `eventbus_workqueue_handler_panics_total` | Counter | handler panic 次数 |

未设置全局 `MeterProvider` 时为零开销。

---

## 类型

### TaskQueueDispatcher

```go
type TaskQueueDispatcher struct {
    Handle *gotask.TaskHandle
}
```

实现 `eventbus.Dispatcher` 接口。将 `Event` + `Handlers` 打包为 `EventBody`，通过 `Handle.SendToTaskQueue()` 发送到 gotask 工作池。

### EventBody

```go
type EventBody struct {
    Event    eventbus.Event
    Handlers []eventbus.Handler
}
```

实现 `gotask.IBody` 接口，携带事件和处理器进入工作队列。

### EventTask

```go
type EventTask struct {
    Name string
}
```

实现 `gotask.ITask` 接口，是工作池中的执行单元。内部遍历所有 handler 依次执行，每个 handler 有独立的 panic 隔离。

---

## Panic 隔离

`EventTask.Execute` 提供两级 panic 保护：

1. **Task 级别** — 整个 Execute 的 recover，防止单个事件派发导致工作池崩溃
2. **Handler 级别** — 每个 handler 独立 recover，一个 handler panic 不影响后续 handler 执行

两级 panic 均触发 `eventbus_workqueue_handler_panics_total` 计数。
