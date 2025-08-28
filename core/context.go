package core

import (
	"log"
	"net/http"
	"os"
	"sync"
)

type Logger interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
	Debug(msg string, args ...any)
}

type Cache interface {
	Get(key string) (any, bool)
	Set(key string, value any) error
	Delete(key string) error
}

type ActionContext struct {
	HTTPClient *http.Client
	Logger     Logger
	Cache      Cache
	Config     map[string]any
	mu         sync.RWMutex
	extras     map[string]any
}

type ActionOption func(*ActionContext)

func NewActionContext() *ActionContext {
	return &ActionContext{
		Config: make(map[string]any),
		extras: make(map[string]any),
	}
}

func WithHTTPClient(client *http.Client) ActionOption {
	return func(ctx *ActionContext) {
		ctx.HTTPClient = client
	}
}

func WithLogger(logger Logger) ActionOption {
	return func(ctx *ActionContext) {
		ctx.Logger = logger
	}
}

func WithCache(cache Cache) ActionOption {
	return func(ctx *ActionContext) {
		ctx.Cache = cache
	}
}

func WithConfig(config map[string]any) ActionOption {
	return func(ctx *ActionContext) {
		ctx.Config = config
	}
}

func WithExtra(key string, value any) ActionOption {
	return func(ctx *ActionContext) {
		ctx.mu.Lock()
		defer ctx.mu.Unlock()
		ctx.extras[key] = value
	}
}

func (ctx *ActionContext) Get(key string) (any, bool) {
	ctx.mu.RLock()
	defer ctx.mu.RUnlock()
	val, ok := ctx.extras[key]
	return val, ok
}

func (ctx *ActionContext) Set(key string, value any) {
	ctx.mu.Lock()
	defer ctx.mu.Unlock()
	ctx.extras[key] = value
}

func (ctx *ActionContext) ApplyOptions(opts ...ActionOption) {
	for _, opt := range opts {
		opt(ctx)
	}
	
	if ctx.Logger == nil {
		ctx.Logger = &DefaultLogger{}
	}
	
	if ctx.HTTPClient == nil {
		ctx.HTTPClient = http.DefaultClient
	}
}

func (ctx *ActionContext) GetOptions() []ActionOption {
	return []ActionOption{
		WithHTTPClient(ctx.HTTPClient),
		WithLogger(ctx.Logger),
		WithCache(ctx.Cache),
		WithConfig(ctx.Config),
	}
}

type DefaultLogger struct{}

func (l *DefaultLogger) Info(msg string, args ...any) {
	log.Printf("[INFO] "+msg, args...)
}

func (l *DefaultLogger) Error(msg string, args ...any) {
	log.Printf("[ERROR] "+msg, args...)
}

func (l *DefaultLogger) Debug(msg string, args ...any) {
	if os.Getenv("DEBUG") != "" {
		log.Printf("[DEBUG] "+msg, args...)
	}
}

type MemoryCache struct {
	data map[string]any
	mu   sync.RWMutex
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		data: make(map[string]any),
	}
}

func (c *MemoryCache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.data[key]
	return val, ok
}

func (c *MemoryCache) Set(key string, value any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
	return nil
}

func (c *MemoryCache) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
	return nil
}