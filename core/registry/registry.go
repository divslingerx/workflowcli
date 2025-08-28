package registry

import (
	"fmt"
	"sync"

	"github.com/tmctoolkit/toolbox/core"
)

type Registry struct {
	mu     sync.RWMutex
	tools  map[string]core.Tool
	byCategory map[string][]core.Tool
}

var (
	defaultRegistry *Registry
	once           sync.Once
)

func GetRegistry() *Registry {
	once.Do(func() {
		defaultRegistry = &Registry{
			tools:      make(map[string]core.Tool),
			byCategory: make(map[string][]core.Tool),
		}
	})
	return defaultRegistry
}

func (r *Registry) RegisterTool(tool core.Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	metadata := tool.Metadata()
	if _, exists := r.tools[metadata.Name]; exists {
		return fmt.Errorf("tool %s already registered", metadata.Name)
	}

	r.tools[metadata.Name] = tool
	r.byCategory[metadata.Category] = append(r.byCategory[metadata.Category], tool)
	return nil
}

func (r *Registry) GetTool(name string) (core.Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tool, exists := r.tools[name]
	return tool, exists
}

func (r *Registry) GetToolsByCategory(category string) []core.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.byCategory[category]
}

func (r *Registry) GetAllTools() []core.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	tools := make([]core.Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

func (r *Registry) GetCategories() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	categories := make([]string, 0, len(r.byCategory))
	for category := range r.byCategory {
		categories = append(categories, category)
	}
	return categories
}

func RegisterTool(tool core.Tool) error {
	return GetRegistry().RegisterTool(tool)
}