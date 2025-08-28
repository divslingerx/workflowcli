package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Config struct {
	Global map[string]any            `json:"global"`
	Tools  map[string]map[string]any `json:"tools"`
	mu     sync.RWMutex
}

var (
	defaultConfig *Config
	once         sync.Once
	configPath   = "config/config.json"
)

func GetConfig() *Config {
	once.Do(func() {
		defaultConfig = &Config{
			Global: make(map[string]any),
			Tools:  make(map[string]map[string]any),
		}
		defaultConfig.Load()
	})
	return defaultConfig
}

func (c *Config) Load() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	file, err := os.Open(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			c.setDefaults()
			return c.Save()
		}
		return err
	}
	defer file.Close()

	return json.NewDecoder(file).Decode(c)
}

func (c *Config) Save() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.Create(configPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(c)
}

func (c *Config) setDefaults() {
	c.Global = map[string]any{
		"outputDirectory": "output",
		"logLevel":        "info",
		"theme":           "default",
		"dateFormat":      "2006-01-02_15-04-05",
	}

	c.Tools = map[string]map[string]any{
		"CSV Helper": {
			"defaultDelimiter": ",",
			"defaultEncoding":  "utf-8",
			"skipHeader":       true,
		},
	}
}

func (c *Config) GetGlobal(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, exists := c.Global[key]
	return val, exists
}

func (c *Config) SetGlobal(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Global[key] = value
}

func (c *Config) GetToolConfig(toolName string) (map[string]any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	config, exists := c.Tools[toolName]
	return config, exists
}

func (c *Config) SetToolConfig(toolName string, config map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Tools[toolName] = config
}

func (c *Config) GetOutputPath(category, tool, action string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	baseDir, _ := c.Global["outputDirectory"].(string)
	if baseDir == "" {
		baseDir = "output"
	}
	
	dateFormat, _ := c.Global["dateFormat"].(string)
	if dateFormat == "" {
		dateFormat = "2006-01-02_15-04-05"
	}
	
	timestamp := fmt.Sprintf("%s", filepath.Base(filepath.Dir(os.Args[0])))
	
	return filepath.Join(baseDir, category, tool, action, timestamp)
}