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
	"github.com/nfnt/resize"
)

type BulkResizeAction struct{}

func NewBulkResizeAction() *BulkResizeAction {
	return &BulkResizeAction{}
}

func (a *BulkResizeAction) Name() string {
	return "Bulk Resize Images"
}

func (a *BulkResizeAction) Description() string {
	return "Resize multiple images with various sizing options"
}

func (a *BulkResizeAction) Config() core.ActionConfig {
	return core.ActionConfig{
		Name:          a.Name(),
		Description:   a.Description(),
		AcceptedFiles: []string{".jpg", ".jpeg", ".png", ".gif", ".webp"},
		OutputFiles:   []string{".jpg", ".png", ".gif"},
		Chainable:     true,
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"inputFiles": map[string]any{
					"type":        "array",
					"description": "List of image files to resize",
					"items": map[string]any{
						"type": "string",
					},
				},
				"inputDirectory": map[string]any{
					"type":        "string",
					"description": "Directory containing images to resize (alternative to inputFiles)",
				},
				"outputDirectory": map[string]any{
					"type":        "string",
					"description": "Output directory for resized images",
				},
				"width": map[string]any{
					"type":        "integer",
					"description": "Target width (0 to maintain aspect ratio)",
				},
				"height": map[string]any{
					"type":        "integer",
					"description": "Target height (0 to maintain aspect ratio)",
				},
				"mode": map[string]any{
					"type":        "string",
					"description": "Resize mode: thumbnail (fit within), resize (exact), or maintain (aspect ratio)",
					"default":     "thumbnail",
					"enum":        []string{"thumbnail", "resize", "maintain"},
				},
				"resampleFilter": map[string]any{
					"type":        "string",
					"description": "Resampling filter: lanczos3, lanczos2, bicubic, bilinear, nearestneighbor",
					"default":     "lanczos3",
				},
				"quality": map[string]any{
					"type":        "integer",
					"description": "JPEG quality (1-100)",
					"default":     85,
				},
				"format": map[string]any{
					"type":        "string",
					"description": "Output format: jpeg, png, gif, or keep",
					"default":     "keep",
				},
				"suffix": map[string]any{
					"type":        "string",
					"description": "Suffix to add to resized files",
					"default":     "_resized",
				},
				"overwrite": map[string]any{
					"type":        "boolean",
					"description": "Overwrite existing files",
					"default":     false,
				},
			},
		},
	}
}

func (a *BulkResizeAction) Run(input core.ActionInput, output *core.ActionOutput, opts ...core.ActionOption) error {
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
				if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" {
					files = append(files, filepath.Join(inputDir, entry.Name()))
				}
			}
		}
		ctx.Logger.Info("Found %d images in directory", len(files))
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
		outputDir = fmt.Sprintf("output/images/resize/%s", time.Now().Format("2006-01-02_15-04-05"))
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	targetWidth := 0
	if w, ok := input.Data["width"].(float64); ok {
		targetWidth = int(w)
	}

	targetHeight := 0
	if h, ok := input.Data["height"].(float64); ok {
		targetHeight = int(h)
	}

	if targetWidth == 0 && targetHeight == 0 {
		return fmt.Errorf("at least one of width or height must be specified")
	}

	mode := "thumbnail"
	if m, ok := input.Data["mode"].(string); ok {
		mode = m
	}

	resampleFilter := "lanczos3"
	if f, ok := input.Data["resampleFilter"].(string); ok {
		resampleFilter = f
	}

	quality := 85
	if q, ok := input.Data["quality"].(float64); ok {
		quality = int(q)
	}

	outputFormat := "keep"
	if f, ok := input.Data["format"].(string); ok {
		outputFormat = f
	}

	suffix := "_resized"
	if s, ok := input.Data["suffix"].(string); ok {
		suffix = s
	}

	overwrite := false
	if o, ok := input.Data["overwrite"].(bool); ok {
		overwrite = o
	}

	processedCount := 0
	errorCount := 0

	for _, inputFile := range files {
		err := a.resizeImage(inputFile, outputDir, targetWidth, targetHeight, mode, resampleFilter, quality, outputFormat, suffix, overwrite, ctx)
		if err != nil {
			output.Logs = append(output.Logs, fmt.Sprintf("Error processing %s: %v", inputFile, err))
			ctx.Logger.Error("Failed to resize %s: %v", inputFile, err)
			errorCount++
		} else {
			processedCount++
			baseName := filepath.Base(inputFile)
			ext := filepath.Ext(baseName)
			nameWithoutExt := strings.TrimSuffix(baseName, ext)
			
			if outputFormat != "keep" {
				ext = "." + outputFormat
			}
			
			outputFile := filepath.Join(outputDir, nameWithoutExt+suffix+ext)
			output.Files = append(output.Files, outputFile)
			output.Logs = append(output.Logs, fmt.Sprintf("Resized %s", inputFile))
			ctx.Logger.Info("Resized %s to %s", inputFile, outputFile)
		}
	}

	output.Data["processedCount"] = processedCount
	output.Data["errorCount"] = errorCount
	output.Data["totalFiles"] = len(files)
	output.Logs = append(output.Logs, fmt.Sprintf("Processed %d/%d files successfully", processedCount, len(files)))
	
	// Mark output as chainable and set file types
	output.Chainable = true
	core.UpdateOutputFileTypes(output)

	return nil
}

func (a *BulkResizeAction) resizeImage(inputPath, outputDir string, targetWidth, targetHeight int, mode, resampleFilter string, quality int, outputFormat, suffix string, overwrite bool, ctx *core.ActionContext) error {
	srcFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open image: %w", err)
	}
	defer srcFile.Close()

	src, format, err := image.Decode(srcFile)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	var interpolation resize.InterpolationFunction
	switch resampleFilter {
	case "lanczos3":
		interpolation = resize.Lanczos3
	case "lanczos2":
		interpolation = resize.Lanczos2
	case "bicubic":
		interpolation = resize.Bicubic
	case "bilinear":
		interpolation = resize.Bilinear
	case "nearestneighbor":
		interpolation = resize.NearestNeighbor
	default:
		interpolation = resize.Lanczos3
	}

	var dst image.Image
	switch mode {
	case "thumbnail":
		dst = resize.Thumbnail(uint(targetWidth), uint(targetHeight), src, interpolation)
	case "resize":
		dst = resize.Resize(uint(targetWidth), uint(targetHeight), src, interpolation)
	case "maintain":
		if targetWidth == 0 {
			dst = resize.Resize(0, uint(targetHeight), src, interpolation)
		} else if targetHeight == 0 {
			dst = resize.Resize(uint(targetWidth), 0, src, interpolation)
		} else {
			dst = resize.Thumbnail(uint(targetWidth), uint(targetHeight), src, interpolation)
		}
	default:
		dst = resize.Thumbnail(uint(targetWidth), uint(targetHeight), src, interpolation)
	}

	baseName := filepath.Base(inputPath)
	ext := filepath.Ext(baseName)
	nameWithoutExt := strings.TrimSuffix(baseName, ext)

	if outputFormat == "keep" {
		outputFormat = format
	} else if outputFormat == "jpeg" && format == "jpg" {
		outputFormat = "jpeg"
	}

	outputExt := ext
	if outputFormat != format {
		switch outputFormat {
		case "jpeg", "jpg":
			outputExt = ".jpg"
		case "png":
			outputExt = ".png"
		case "gif":
			outputExt = ".gif"
		}
	}

	outputPath := filepath.Join(outputDir, nameWithoutExt+suffix+outputExt)

	if !overwrite {
		if _, err := os.Stat(outputPath); err == nil {
			return fmt.Errorf("output file already exists: %s", outputPath)
		}
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	switch outputFormat {
	case "jpeg", "jpg":
		err = jpeg.Encode(outputFile, dst, &jpeg.Options{Quality: quality})
	case "png":
		err = png.Encode(outputFile, dst)
	case "gif":
		err = gif.Encode(outputFile, dst, nil)
	default:
		err = fmt.Errorf("unsupported output format: %s", outputFormat)
	}

	return err
}