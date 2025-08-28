package actions

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tmctoolkit/toolbox/core"
)

type FormatAction struct{}

func NewFormatAction() *FormatAction {
	return &FormatAction{}
}

func (a *FormatAction) Name() string {
	return "Format CSV"
}

func (a *FormatAction) Description() string {
	return "Format and clean CSV files - change delimiter, trim spaces, etc."
}

func (a *FormatAction) Config() core.ActionConfig {
	return core.ActionConfig{
		Name:        a.Name(),
		Description: a.Description(),
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"inputFile": map[string]any{
					"type":        "string",
					"description": "Input CSV file path",
				},
				"outputFile": map[string]any{
					"type":        "string",
					"description": "Output CSV file path",
				},
				"delimiter": map[string]any{
					"type":        "string",
					"description": "Output delimiter",
					"default":     ",",
				},
				"trimSpaces": map[string]any{
					"type":        "boolean",
					"description": "Trim spaces from values",
					"default":     true,
				},
				"uppercase": map[string]any{
					"type":        "boolean",
					"description": "Convert headers to uppercase",
					"default":     false,
				},
			},
			"required": []string{"inputFile"},
		},
	}
}

func (a *FormatAction) Run(input core.ActionInput, output *core.ActionOutput, opts ...core.ActionOption) error {
	ctx := core.NewActionContext()
	ctx.ApplyOptions(opts...)
	inputFile, ok := input.Data["inputFile"].(string)
	if !ok {
		return fmt.Errorf("inputFile is required")
	}

	outputFile, ok := input.Data["outputFile"].(string)
	if !ok {
		outputFile = fmt.Sprintf("output/csv/format/formatted_%s.csv", time.Now().Format("20060102_150405"))
	}

	delimiter := ","
	if d, ok := input.Data["delimiter"].(string); ok && len(d) > 0 {
		delimiter = d
	}

	trimSpaces := true
	if trim, ok := input.Data["trimSpaces"].(bool); ok {
		trimSpaces = trim
	}

	uppercase := false
	if upper, ok := input.Data["uppercase"].(bool); ok {
		uppercase = upper
	}

	inFile, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inFile.Close()

	reader := csv.NewReader(inFile)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read CSV: %w", err)
	}

	os.MkdirAll(filepath.Dir(outputFile), 0755)

	outFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	writer := csv.NewWriter(outFile)
	writer.Comma = rune(delimiter[0])
	defer writer.Flush()

	for i, record := range records {
		formattedRecord := make([]string, len(record))
		for j, field := range record {
			if trimSpaces {
				field = strings.TrimSpace(field)
			}
			if uppercase && i == 0 {
				field = strings.ToUpper(field)
			}
			formattedRecord[j] = field
		}
		
		if err := writer.Write(formattedRecord); err != nil {
			output.Logs = append(output.Logs, fmt.Sprintf("Failed to write record %d: %v", i, err))
			continue
		}
	}

	output.Files = append(output.Files, outputFile)
	output.Data["recordCount"] = len(records)
	output.Data["outputFile"] = outputFile
	output.Logs = append(output.Logs, fmt.Sprintf("Formatted %d records to %s", len(records), outputFile))
	ctx.Logger.Info("Formatted %d records to %s", len(records), outputFile)

	return nil
}