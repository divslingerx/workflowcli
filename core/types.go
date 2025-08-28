package core

type ActionInput struct {
	Data map[string]any `json:"data"`
}

type ActionOutput struct {
	Data         map[string]any `json:"data"`
	Files        []string       `json:"files"`
	Logs         []string       `json:"logs"`
	Chainable    bool           `json:"chainable"`
	FileTypes    []string       `json:"fileTypes"`    // Actual file extensions produced e.g., [".jpg", ".png"]
}

type ActionConfig struct {
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	Schema         map[string]any `json:"schema,omitempty"`
	Defaults       map[string]any `json:"defaults,omitempty"`
	AcceptedFiles  []string       `json:"acceptedFiles,omitempty"`  // File extensions this action accepts e.g., [".csv", ".json"] or ["*"]
	OutputFiles    []string       `json:"outputFiles,omitempty"`    // File extensions this action produces
	Chainable      bool           `json:"chainable"`                // Whether output can be chained
}

type Action interface {
	Name() string
	Description() string
	Config() ActionConfig
	Run(input ActionInput, output *ActionOutput, opts ...ActionOption) error
}

type ToolMetadata struct {
	Name        string         `json:"name"`
	Category    string         `json:"category"`
	Subcategory string         `json:"subcategory,omitempty"`
	Description string         `json:"description"`
	Config      map[string]any `json:"config,omitempty"`
}

type Tool interface {
	Metadata() ToolMetadata
	Actions() []Action
}