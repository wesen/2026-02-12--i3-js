package gojamodule

import (
	"context"
	"fmt"

	"github.com/dop251/goja"
	"i3-goja-lib/runtime"
)

// Module installs an i3 object into a goja runtime.
type Module struct {
	vm      *goja.Runtime
	service *runtime.Service
	ctx     context.Context
}

func New(vm *goja.Runtime, service *runtime.Service) *Module {
	return &Module{vm: vm, service: service, ctx: context.Background()}
}

// Install installs the i3 JS API object into the runtime global namespace.
func Install(vm *goja.Runtime, service *runtime.Service) (*goja.Object, error) {
	if vm == nil {
		return nil, fmt.Errorf("runtime is required")
	}
	if service == nil {
		return nil, fmt.Errorf("service is required")
	}
	m := New(vm, service)
	obj := vm.NewObject()

	if err := obj.Set("command", m.command); err != nil {
		return nil, err
	}
	if err := obj.Set("getVersion", m.getVersion); err != nil {
		return nil, err
	}
	if err := obj.Set("getWorkspaces", m.getWorkspaces); err != nil {
		return nil, err
	}
	if err := obj.Set("on", m.on); err != nil {
		return nil, err
	}
	if err := obj.Set("poll", m.poll); err != nil {
		return nil, err
	}
	if err := obj.Set("startEvents", m.startEvents); err != nil {
		return nil, err
	}
	if err := obj.Set("stopEvents", m.stopEvents); err != nil {
		return nil, err
	}

	if err := vm.Set("i3", obj); err != nil {
		return nil, err
	}
	return obj, nil
}
