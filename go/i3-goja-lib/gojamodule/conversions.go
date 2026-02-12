package gojamodule

import (
	"fmt"

	"github.com/dop251/goja"
)

func stringArg(call goja.FunctionCall, idx int, name string) (string, error) {
	if len(call.Arguments) <= idx {
		return "", fmt.Errorf("%s is required", name)
	}
	value := call.Argument(idx)
	if goja.IsUndefined(value) || goja.IsNull(value) {
		return "", fmt.Errorf("%s is required", name)
	}
	return value.String(), nil
}

func intArgDefault(call goja.FunctionCall, idx int, fallback int) int {
	if len(call.Arguments) <= idx {
		return fallback
	}
	value := call.Argument(idx)
	if goja.IsUndefined(value) || goja.IsNull(value) {
		return fallback
	}
	n := int(value.ToInteger())
	if n <= 0 {
		return fallback
	}
	return n
}

func stringSliceArg(call goja.FunctionCall, idx int, name string) ([]string, error) {
	if len(call.Arguments) <= idx {
		return nil, fmt.Errorf("%s is required", name)
	}
	value := call.Argument(idx)
	if goja.IsUndefined(value) || goja.IsNull(value) {
		return nil, fmt.Errorf("%s is required", name)
	}

	exported := value.Export()
	items, ok := exported.([]any)
	if !ok {
		return nil, fmt.Errorf("%s must be an array", name)
	}

	out := make([]string, 0, len(items))
	for i, item := range items {
		s, ok := item.(string)
		if !ok || s == "" {
			return nil, fmt.Errorf("%s[%d] must be a non-empty string", name, i)
		}
		out = append(out, s)
	}
	return out, nil
}
