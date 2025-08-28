package adapter

import (
	"github.com/tmctoolkit/toolbox/core"
)

type Adapter interface {
	Name() string
	TransformInput(rawInput any) (core.ActionInput, error)
	TransformOutput(output core.ActionOutput) (any, error)
	Execute(action core.Action, rawInput any, opts ...core.ActionOption) (any, error)
}

type BaseAdapter struct {
	name string
}

func NewBaseAdapter(name string) *BaseAdapter {
	return &BaseAdapter{name: name}
}

func (b *BaseAdapter) Name() string {
	return b.name
}

func (b *BaseAdapter) Execute(action core.Action, rawInput any, opts ...core.ActionOption) (any, error) {
	input, err := b.TransformInput(rawInput)
	if err != nil {
		return nil, err
	}

	output := &core.ActionOutput{
		Data:  make(map[string]any),
		Files: []string{},
		Logs:  []string{},
	}

	deps := core.GetDependencyManager()
	defaultOpts := deps.GetDefaultOptions()
	allOpts := append(defaultOpts, opts...)

	if err := action.Run(input, output, allOpts...); err != nil {
		return nil, err
	}

	return b.TransformOutput(*output)
}

func (b *BaseAdapter) TransformInput(rawInput any) (core.ActionInput, error) {
	if input, ok := rawInput.(core.ActionInput); ok {
		return input, nil
	}
	
	if data, ok := rawInput.(map[string]any); ok {
		return core.ActionInput{Data: data}, nil
	}
	
	return core.ActionInput{Data: make(map[string]any)}, nil
}

func (b *BaseAdapter) TransformOutput(output core.ActionOutput) (any, error) {
	return output, nil
}