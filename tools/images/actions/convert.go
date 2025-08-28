package actions

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tmctoolkit/toolbox/core"
)

type ConvertFormatAction struct{}

func NewConvertFormatAction() *ConvertFormatAction {
	return &ConvertFormatAction{}
}

func (a *ConvertFormatAction) Name() string {
	return "Convert Image Format"
}

func (a *ConvertFormatAction) Description() string {
	return "Convert images between different formats (JPEG, PNG, GIF)"
}

func (a *ConvertFormatAction) Config() core.ActionConfig {
	return core.ActionConfig{
		Name:          a.Name(),
		Description:   a.Description(),
		AcceptedFiles: []string{".jpg", ".jpeg", ".png", ".gif"},
		OutputFiles:   []string{".jpg", ".png", ".gif"},
		Chainable:     true,
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"inputFiles": map[string]any{
					"type":        "array",
					"description": "List of image files to convert",
					"items": map[string]any{
						"type": "string",
					},
				},
				"inputDirectory": map[string]any{
					"type":        "string",
					"description": "Directory containing images to convert",
				},
				"outputDirectory": map[string]any{
					"type":        "string",
					"description": "Output directory for converted images",
				},
				"format": map[string]any{
					"type":        "string",
					"description": "Target format: jpeg, png, gif",
					"enum":        []string{"jpeg", "png", "gif"},
				},
				"quality": map[string]any{
					"type":        "integer",
					"description": "JPEG quality (1-100)",
					"default":     85,
				},
				"keepOriginal": map[string]any{
					"type":        "boolean",
					"description": "Keep original files",
					"default":     true,
				},
			},
			"required": []string{"format"},
		},
	}
}

func (a *ConvertFormatAction) Run(input core.ActionInput, output *core.ActionOutput, opts ...core.ActionOption) error {
	ctx := core.NewActionContext()
	ctx.ApplyOptions(opts...)

	targetFormat, ok := input.Data["format"].(string)
	if !ok || targetFormat == "" {
		return fmt.Errorf("target format is required")
	}

	var files []string

	if inputDir, ok := input.Data["inputDirectory"].(string); ok && inputDir != "" {
		entries, err := os.ReadDir(inputDir)
		if err != nil {
			return fmt.Errorf("failed to read directory: %w", err)
		}
		
		for _, entry := range entries {
			if !entry.IsDir() {
				ext := strings.ToLower(filepath.Ext(entry.Name()))
				if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" {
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
		outputDir = fmt.Sprintf("output/images/convert/%s", time.Now().Format("2006-01-02_15-04-05"))
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	quality := 85
	if q, ok := input.Data["quality"].(float64); ok {
		quality = int(q)
	}

	processedCount := 0
	skippedCount := 0
	errorCount := 0

	for _, inputFile := range files {
		currentExt := strings.ToLower(strings.TrimPrefix(filepath.Ext(inputFile), "."))
		targetExt := targetFormat
		if targetFormat == "jpeg" {
			targetExt = "jpg"
		}

		if currentExt == targetExt || (currentExt == "jpg" && targetFormat == "jpeg") {
			output.Logs = append(output.Logs, fmt.Sprintf("Skipped %s (already in target format)", inputFile))
			skippedCount++
			continue
		}

		err := a.convertImage(inputFile, outputDir, targetFormat, quality, ctx)
		if err != nil {
			output.Logs = append(output.Logs, fmt.Sprintf("Error converting %s: %v", inputFile, err))
			ctx.Logger.Error("Failed to convert %s: %v", inputFile, err)
			errorCount++
		} else {
			processedCount++
			baseName := filepath.Base(inputFile)
			nameWithoutExt := strings.TrimSuffix(baseName, filepath.Ext(baseName))
			
			var newExt string
			switch targetFormat {
			case "jpeg":
				newExt = ".jpg"
			case "png":
				newExt = ".png"
			case "gif":
				newExt = ".gif"
			}
			
			outputFile := filepath.Join(outputDir, nameWithoutExt+newExt)
			output.Files = append(output.Files, outputFile)
			output.Logs = append(output.Logs, fmt.Sprintf("Converted %s to %s", inputFile, targetFormat))
			ctx.Logger.Info("Converted %s to %s", inputFile, outputFile)
		}
	}

	output.Data["processedCount"] = processedCount
	output.Data["skippedCount"] = skippedCount
	output.Data["errorCount"] = errorCount
	output.Data["totalFiles"] = len(files)
	output.Logs = append(output.Logs, fmt.Sprintf("Converted %d files, skipped %d, errors %d", processedCount, skippedCount, errorCount))

	// Mark output as chainable and set file types
	output.Chainable = true
	core.UpdateOutputFileTypes(output)

	return nil
}

func (a *ConvertFormatAction) convertImage(inputPath, outputDir, targetFormat string, quality int, ctx *core.ActionContext) error {
	srcFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open image: %w", err)
	}
	defer srcFile.Close()

	img, _, err := image.Decode(srcFile)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	baseName := filepath.Base(inputPath)
	nameWithoutExt := strings.TrimSuffix(baseName, filepath.Ext(baseName))
	
	var outputExt string
	switch targetFormat {
	case "jpeg":
		outputExt = ".jpg"
	case "png":
		outputExt = ".png"
	case "gif":
		outputExt = ".gif"
	default:
		return fmt.Errorf("unsupported format: %s", targetFormat)
	}

	outputPath := filepath.Join(outputDir, nameWithoutExt+outputExt)
	
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	switch targetFormat {
	case "jpeg":
		err = jpeg.Encode(outputFile, img, &jpeg.Options{Quality: quality})
	case "png":
		err = png.Encode(outputFile, img)
	case "gif":
		err = gif.Encode(outputFile, img, nil)
	}

	return err
}