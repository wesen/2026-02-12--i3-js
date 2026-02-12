package gojamodule

import (
	"fmt"
	"time"

	"github.com/dop251/goja"
	"i3-goja-lib/eventcore"
)

func (m *Module) command(call goja.FunctionCall) goja.Value {
	cmd, err := stringArg(call, 0, "command")
	if err != nil {
		panic(m.vm.ToValue(err.Error()))
	}
	results, err := m.service.Command(m.ctx, cmd)
	if err != nil {
		panic(m.vm.ToValue(err.Error()))
	}
	return m.vm.ToValue(results)
}

func (m *Module) getVersion(_ goja.FunctionCall) goja.Value {
	version, err := m.service.GetVersion(m.ctx)
	if err != nil {
		panic(m.vm.ToValue(err.Error()))
	}
	return m.vm.ToValue(version)
}

func (m *Module) getWorkspaces(_ goja.FunctionCall) goja.Value {
	workspaces, err := m.service.GetWorkspaces(m.ctx)
	if err != nil {
		panic(m.vm.ToValue(err.Error()))
	}
	return m.vm.ToValue(workspaces)
}

func (m *Module) on(call goja.FunctionCall) goja.Value {
	topic, err := stringArg(call, 0, "topic")
	if err != nil {
		panic(m.vm.ToValue(err.Error()))
	}
	if len(call.Arguments) < 2 {
		panic(m.vm.ToValue("callback is required"))
	}

	fn, ok := goja.AssertFunction(call.Argument(1))
	if !ok {
		panic(m.vm.ToValue("callback must be a function"))
	}

	unsubscribe, err := m.service.On(topic, func(event eventcore.Event) {
		payload := map[string]any{
			"topic":     event.Topic,
			"timestamp": event.Timestamp.Format(time.RFC3339Nano),
			"payload":   event.Payload,
			"metadata":  event.Metadata,
		}
		if _, err := fn(goja.Undefined(), m.vm.ToValue(payload)); err != nil {
			panic(m.vm.ToValue(fmt.Sprintf("callback failed: %v", err)))
		}
	})
	if err != nil {
		panic(m.vm.ToValue(err.Error()))
	}

	return m.vm.ToValue(func(goja.FunctionCall) goja.Value {
		unsubscribe()
		return goja.Undefined()
	})
}

func (m *Module) poll(call goja.FunctionCall) goja.Value {
	max := intArgDefault(call, 0, 64)
	return m.vm.ToValue(m.service.Poll(max))
}

func (m *Module) startEvents(call goja.FunctionCall) goja.Value {
	topics, err := stringSliceArg(call, 0, "topics")
	if err != nil {
		panic(m.vm.ToValue(err.Error()))
	}
	if err := m.service.StartEvents(m.ctx, topics); err != nil {
		panic(m.vm.ToValue(err.Error()))
	}
	return goja.Undefined()
}

func (m *Module) stopEvents(_ goja.FunctionCall) goja.Value {
	if err := m.service.StopEvents(); err != nil {
		panic(m.vm.ToValue(err.Error()))
	}
	return goja.Undefined()
}
