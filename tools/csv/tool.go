package csv

import (
	"github.com/tmctoolkit/toolbox/core"
	"github.com/tmctoolkit/toolbox/core/registry"
	"github.com/tmctoolkit/toolbox/tools/csv/actions"
)

type CSVTool struct {
	actions []core.Action
}

func New() *CSVTool {
	return &CSVTool{
		actions: []core.Action{
			actions.NewMergeAction(),
			actions.NewFormatAction(),
		},
	}
}

func (t *CSVTool) Metadata() core.ToolMetadata {
	return core.ToolMetadata{
		Name:        "CSV Helper",
		Category:    "Data Processing",
		Subcategory: "CSV",
		Description: "Tools for working with CSV files - merge, format, transform",
		Config: map[string]any{
			"defaultDelimiter": ",",
			"defaultEncoding":  "utf-8",
		},
	}
}

func (t *CSVTool) Actions() []core.Action {
	return t.actions
}

func init() {
	registry.RegisterTool(New())
}