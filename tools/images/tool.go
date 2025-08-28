package images

import (
	"github.com/tmctoolkit/toolbox/core"
	"github.com/tmctoolkit/toolbox/core/registry"
	"github.com/tmctoolkit/toolbox/tools/images/actions"
)

type ImageTool struct {
	actions []core.Action
}

func New() *ImageTool {
	return &ImageTool{
		actions: []core.Action{
			actions.NewBulkResizeAction(),
			actions.NewConvertFormatAction(),
			actions.NewOptimizeAction(),
		},
	}
}

func (t *ImageTool) Metadata() core.ToolMetadata {
	return core.ToolMetadata{
		Name:        "Image Processor",
		Category:    "Media Processing",
		Subcategory: "Images",
		Description: "Tools for image processing - resize, convert, optimize",
		Config: map[string]any{
			"defaultQuality":      85,
			"defaultFormat":       "jpeg",
			"preserveMetadata":    false,
			"defaultResizeMethod": "lanczos",
		},
	}
}

func (t *ImageTool) Actions() []core.Action {
	return t.actions
}

func init() {
	registry.RegisterTool(New())
}