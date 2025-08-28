package core

import (
	"net/http"
	"sync"
	"time"
)

type DependencyManager struct {
	mu         sync.RWMutex
	httpClient *http.Client
	logger     Logger
	cache      Cache
	extras     map[string]any
}

var (
	globalDeps *DependencyManager
	depsOnce   sync.Once
)

func GetDependencyManager() *DependencyManager {
	depsOnce.Do(func() {
		globalDeps = &DependencyManager{
			extras: make(map[string]any),
		}
		globalDeps.initialize()
	})
	return globalDeps
}

func (dm *DependencyManager) initialize() {
	dm.httpClient = &http.Client{
		Timeout: 30 * time.Second,
	}
	
	dm.logger = &DefaultLogger{}
	dm.cache = NewMemoryCache()
}

func (dm *DependencyManager) GetHTTPClient() *http.Client {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.httpClient
}

func (dm *DependencyManager) SetHTTPClient(client *http.Client) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.httpClient = client
}

func (dm *DependencyManager) GetLogger() Logger {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.logger
}

func (dm *DependencyManager) SetLogger(logger Logger) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.logger = logger
}

func (dm *DependencyManager) GetCache() Cache {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.cache
}

func (dm *DependencyManager) SetCache(cache Cache) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.cache = cache
}

func (dm *DependencyManager) RegisterDependency(name string, dep any) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.extras[name] = dep
}

func (dm *DependencyManager) GetDependency(name string) (any, bool) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	dep, ok := dm.extras[name]
	return dep, ok
}

func (dm *DependencyManager) GetDefaultOptions() []ActionOption {
	return []ActionOption{
		WithHTTPClient(dm.GetHTTPClient()),
		WithLogger(dm.GetLogger()),
		WithCache(dm.GetCache()),
	}
}