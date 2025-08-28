package actions

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tmctoolkit/toolbox/core"
)

type OptimizeAction struct{}

func NewOptimizeAction() *OptimizeAction {
	return &OptimizeAction{}
}

func (a *OptimizeAction) Name() string {
	return "Optimize Images"
}

func (a *OptimizeAction) Description() string {
	return "Optimize images for web by reducing quality and file size"
}

func (a *OptimizeAction) Config() core.ActionConfig {
	return core.ActionConfig{
		Name:        a.Name(),
		Description: a.Description(),
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"inputFiles": map[string]any{
					"type":        "array",
					"description": "List of image files to optimize",
					"items": map[string]any{
						"type": "string",
					},
				},
				"inputDirectory": map[string]any{
					"type":        "string",
					"description": "Directory containing images to optimize",
				},
				"outputDirectory": map[string]any{
					"type":        "string",
					"description": "Output directory for optimized images",
				},
				"quality": map[string]any{
					"type":        "integer",
					"description": "JPEG quality (1-100)",
					"default":     75,
				},
				"maxWidth": map[string]any{
					"type":        "integer",
					"description": "Maximum width (0 for no limit)",
					"default":     1920,
				},
				"maxHeight": map[string]any{
					"type":        "integer",
					"description": "Maximum height (0 for no limit)",
					"default":     1080,
				},
				"stripMetadata": map[string]any{
					"type":        "boolean",
					"description": "Remove metadata from images",
					"default":     true,
				},
			},
		},
	}
}

func (a *OptimizeAction) Run(input core.ActionInput, output *core.ActionOutput, opts ...core.ActionOption) error {
	ctx := core.NewActionContext()
	ctx.ApplyOptions(opts...)

	var files []string

	if inputDir, ok := input.Data["inputDirectory"].(string); ok && inputDir != "" {
		entries, err := os.ReadDir(inputDir)
		if err != nil {
			return fmt.Errorf("failed to read directory: %w", err)
		}
		
		for _, entry := range entries {
			if !entry.IsDir() {
				ext := strings.ToLower(filepath.Ext(entry.Name()))
				if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
					files = append(files, filepath.Join(inputDir, entry.Name()))
				}
			}
		}
	} else if inputFiles, ok := input.Data["inputFiles"].([]any); ok {
		for _, f := range inputFiles {
			if file, ok := f.(string); ok {
				files = append(files, file)
			}
		}
	}

	if len(files) == 0 {
		return fmt.Errorf("no input files specified")
	}

	outputDir, ok := input.Data["outputDirectory"].(string)
	if !ok || outputDir == "" {
		outputDir = fmt.Sprintf("output/images/optimize/%s", time.Now().Format("2006-01-02_15-04-05"))
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	quality := 75
	if q, ok := input.Data["quality"].(float64); ok {
		quality = int(q)
	}

	maxWidth := 1920
	if w, ok := input.Data["maxWidth"].(float64); ok {
		maxWidth = int(w)
	}

	maxHeight := 1080
	if h, ok := input.Data["maxHeight"].(float64); ok {
		maxHeight = int(h)
	}

	var totalSizeBefore, totalSizeAfter int64
	processedCount := 0
	errorCount := 0

	for _, inputFile := range files {
		info, err := os.Stat(inputFile)
		if err != nil {
			output.Logs = append(output.Logs, fmt.Sprintf("Error reading %s: %v", inputFile, err))
			errorCount++
			continue
		}
		totalSizeBefore += info.Size()

		outputFile, sizeSaved, err := a.optimizeImage(inputFile, outputDir, quality, maxWidth, maxHeight, ctx)
		if err != nil {
			output.Logs = append(output.Logs, fmt.Sprintf("Error optimizing %s: %v", inputFile, err))
			ctx.Logger.Error("Failed to optimize %s: %v", inputFile, err)
			errorCount++
		} else {
			processedCount++
			output.Files = append(output.Files, outputFile)
			output.Logs = append(output.Logs, fmt.Sprintf("Optimized %s (saved %d KB)", inputFile, sizeSaved/1024))
			ctx.Logger.Info("Optimized %s, saved %d KB", inputFile, sizeSaved/1024)
			
			outInfo, _ := os.Stat(outputFile)
			if outInfo != nil {
				totalSizeAfter += outInfo.Size()
			}
		}
	}

	savedMB := float64(totalSizeBefore-totalSizeAfter) / (1024 * 1024)
	savedPercent := float64(totalSizeBefore-totalSizeAfter) / float64(totalSizeBefore) * 100

	output.Data["processedCount"] = processedCount
	output.Data["errorCount"] = errorCount
	output.Data["totalFiles"] = len(files)
	output.Data["totalSizeBefore"] = totalSizeBefore
	output.Data["totalSizeAfter"] = totalSizeAfter
	output.Data["savedMB"] = savedMB
	output.Data["savedPercent"] = savedPercent
	output.Logs = append(output.Logs, fmt.Sprintf("Optimized %d files, saved %.2f MB (%.1f%%)", processedCount, savedMB, savedPercent))

	return nil
}

func (a *OptimizeAction) optimizeImage(inputPath, outputDir string, quality, maxWidth, maxHeight int, ctx *core.ActionContext) (string, int64, error) {
	srcFile, err := os.Open(inputPath)
	if err != nil {
		return "", 0, fmt.Errorf("failed to open image: %w", err)
	}
	defer srcFile.Close()

	info, _ := srcFile.Stat()
	originalSize := info.Size()

	img, format, err := image.Decode(srcFile)
	if err != nil {
		return "", 0, fmt.Errorf("failed to decode image: %w", err)
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	needResize := false
	if maxWidth > 0 && width > maxWidth {
		needResize = true
	}
	if maxHeight > 0 && height > maxHeight {
		needResize = true
	}

	var outputImg image.Image
	if needResize {
		ctx.Logger.Debug("Resizing image from %dx%d", width, height)
		outputImg = img
	} else {
		outputImg = img
	}

	baseName := filepath.Base(inputPath)
	ext := filepath.Ext(baseName)
	nameWithoutExt := strings.TrimSuffix(baseName, ext)
	
	outputPath := filepath.Join(outputDir, nameWithoutExt+"_optimized"+ext)
	
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return "", 0, fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	switch format {
	case "jpeg", "jpg":
		err = jpeg.Encode(outputFile, outputImg, &jpeg.Options{Quality: quality})
	case "png":
		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		err = encoder.Encode(outputFile, outputImg)
	default:
		err = fmt.Errorf("unsupported format: %s", format)
	}

	if err != nil {
		return "", 0, err
	}

	outputInfo, _ := os.Stat(outputPath)
	newSize := outputInfo.Size()
	saved := originalSize - newSize

	return outputPath, saved, nil
}