# 🧰 TMC Toolbox Framework

A modular, extensible toolbox framework in Go supporting multiple frontends (CLI, TUI, REST API, Slack).

## Architecture

### Core Concepts

- **Tools**: Logical groupings of functionality (e.g., CSV Helper, Image Processor)
- **Actions**: Specific operations within tools
- **Adapters**: Platform-specific interfaces (TUI, REST, Slack, etc.)
- **Dependency Injection**: Shared services via functional options

### Key Features

- **Platform-agnostic**: Same business logic works across all frontends
- **Auto-discovery**: Tools self-register via `init()` functions
- **Config-driven**: Hierarchical configuration (Global → Tool → Action)
- **Dependency injection**: Shared HTTP clients, loggers, caches
- **Single binary**: Compiles to one executable for all platforms

## Quick Start

```bash
# Build the toolbox
go build -o toolbox cmd/toolbox/main.go

# List available tools
./toolbox -list

# Run an action
./toolbox -tool "CSV Helper" -action "Merge CSV Files" -input config.json

# Start REST API server
./toolbox -rest -port 8080
```

## Adding a New Tool

1. Create folder under `/tools/your-tool/`
2. Implement Tool and Action interfaces:

```go
package yourtool

import (
    "github.com/tmctoolkit/toolbox/core"
    "github.com/tmctoolkit/toolbox/core/registry"
)

type YourTool struct {
    actions []core.Action
}

func (t *YourTool) Metadata() core.ToolMetadata {
    return core.ToolMetadata{
        Name:        "Your Tool",
        Category:    "Category",
        Description: "Tool description",
    }
}

func (t *YourTool) Actions() []core.Action {
    return t.actions
}

func init() {
    registry.RegisterTool(New())
}
```

3. Build and run - your tool is automatically available!

## Project Structure

```
/cmd/toolbox/       # Main entry point
/core/              # Core framework
  /registry/        # Tool registry
  /adapter/         # Adapter interfaces  
  /config/          # Configuration management
/tools/             # Tool implementations
  /csv/             # CSV helper tool
  /images/          # Image processor tool
/adapters/          # Frontend adapters
  /tui/             # Terminal UI (Bubble Tea)
  /rest/            # REST API
  /slack/           # Slack bot
/config/            # Configuration files
/output/            # Generated outputs
```

## Dependency Injection

Actions receive shared dependencies via functional options:

```go
func (a *MyAction) Run(input core.ActionInput, output *core.ActionOutput, opts ...core.ActionOption) error {
    ctx := core.NewActionContext()
    ctx.ApplyOptions(opts...)
    
    // Use injected dependencies
    ctx.Logger.Info("Processing...")
    resp, err := ctx.HTTPClient.Get("https://api.example.com")
    // ...
}
```

## Configuration

Hierarchical configuration in `config/config.json`:

```json
{
  "global": {
    "outputDirectory": "output",
    "logLevel": "info"
  },
  "tools": {
    "CSV Helper": {
      "defaultDelimiter": ",",
      "skipHeader": true
    }
  }
}
```

## License

MIT