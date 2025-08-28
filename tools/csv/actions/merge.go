package actions

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/tmctoolkit/toolbox/core"
)

type MergeAction struct{}

func NewMergeAction() *MergeAction {
	return &MergeAction{}
}

func (a *MergeAction) Name() string {
	return "Merge CSV Files"
}

func (a *MergeAction) Description() string {
	return "Merge multiple CSV files into a single file"
}

func (a *MergeAction) Config() core.ActionConfig {
	return core.ActionConfig{
		Name:          a.Name(),
		Description:   a.Description(),
		AcceptedFiles: []string{".csv"},
		OutputFiles:   []string{".csv"},
		Chainable:     true,
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"inputFiles": map[string]any{
					"type":        "array",
					"description": "List of CSV files to merge",
					"items": map[string]any{
						"type": "string",
					},
				},
				"outputFile": map[string]any{
					"type":        "string",
					"description": "Output CSV file path",
				},
				"skipHeader": map[string]any{
					"type":        "boolean",
					"description": "Skip header row in subsequent files",
					"default":     true,
				},
			},
			"required": []string{"inputFiles", "outputFile"},
		},
	}
}

func (a *MergeAction) Run(input core.ActionInput, output *core.ActionOutput, opts ...core.ActionOption) error {
	ctx := core.NewActionContext()
	ctx.ApplyOptions(opts...)
	inputFiles, ok := input.Data["inputFiles"].([]any)
	if !ok {
		return fmt.Errorf("inputFiles must be an array")
	}

	outputFile, ok := input.Data["outputFile"].(string)
	if !ok {
		outputFile = fmt.Sprintf("output/csv/merge/merged_%s.csv", time.Now().Format("20060102_150405"))
	}

	skipHeader := true
	if skip, ok := input.Data["skipHeader"].(bool); ok {
		skipHeader = skip
	}

	os.MkdirAll(filepath.Dir(outputFile), 0755)

	outFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	writer := csv.NewWriter(outFile)
	defer writer.Flush()

	headerWritten := false
	rowCount := 0

	for i, fileInterface := range inputFiles {
		fileName, ok := fileInterface.(string)
		if !ok {
			output.Logs = append(output.Logs, fmt.Sprintf("Skipping invalid file at index %d", i))
			continue
		}

		file, err := os.Open(fileName)
		if err != nil {
			output.Logs = append(output.Logs, fmt.Sprintf("Failed to open %s: %v", fileName, err))
			continue
		}

		reader := csv.NewReader(file)
		records, err := reader.ReadAll()
		file.Close()

		if err != nil {
			output.Logs = append(output.Logs, fmt.Sprintf("Failed to read %s: %v", fileName, err))
			continue
		}

		startRow := 0
		if skipHeader && headerWritten && len(records) > 0 {
			startRow = 1
		}

		for j := startRow; j < len(records); j++ {
			if err := writer.Write(records[j]); err != nil {
				output.Logs = append(output.Logs, fmt.Sprintf("Failed to write record: %v", err))
				continue
			}
			rowCount++
		}

		if !headerWritten && len(records) > 0 {
			headerWritten = true
		}

		output.Logs = append(output.Logs, fmt.Sprintf("Processed %s: %d records", fileName, len(records)-startRow))
		ctx.Logger.Info("Processed file %s: %d records", fileName, len(records)-startRow)
	}

	output.Files = append(output.Files, outputFile)
	output.Data["rowCount"] = rowCount
	output.Data["outputFile"] = outputFile
	output.Logs = append(output.Logs, fmt.Sprintf("Merged %d total records into %s", rowCount, outputFile))

	// Mark output as chainable
	output.Chainable = true
	core.UpdateOutputFileTypes(output)

	return nil
}