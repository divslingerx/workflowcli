package core

import (
	"path/filepath"
	"strings"
)

// CanChainActions checks if targetAction can accept the output from sourceOutput
func CanChainActions(sourceOutput ActionOutput, targetAction Action) bool {
	// If source isn't chainable, can't chain
	if !sourceOutput.Chainable {
		return false
	}

	targetConfig := targetAction.Config()
	
	// If target accepts any files ("*"), it's compatible
	for _, accepted := range targetConfig.AcceptedFiles {
		if accepted == "*" {
			return true
		}
	}

	// Check if any of the output file types match accepted types
	for _, outputType := range sourceOutput.FileTypes {
		for _, accepted := range targetConfig.AcceptedFiles {
			if strings.EqualFold(outputType, accepted) {
				return true
			}
		}
	}

	// Also check actual file extensions from Files list
	for _, file := range sourceOutput.Files {
		ext := strings.ToLower(filepath.Ext(file))
		for _, accepted := range targetConfig.AcceptedFiles {
			if strings.EqualFold(ext, accepted) {
				return true
			}
		}
	}

	return false
}

// GetCompatibleActions returns all actions that can accept the output from sourceOutput
func GetCompatibleActions(sourceOutput ActionOutput, allActions []Action) []Action {
	var compatible []Action
	
	for _, action := range allActions {
		if CanChainActions(sourceOutput, action) {
			compatible = append(compatible, action)
		}
	}
	
	return compatible
}

// ExtractFileTypes extracts unique file extensions from a list of file paths
func ExtractFileTypes(files []string) []string {
	typeMap := make(map[string]bool)
	
	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file))
		if ext != "" {
			typeMap[ext] = true
		}
	}
	
	var types []string
	for ext := range typeMap {
		types = append(types, ext)
	}
	
	return types
}

// UpdateOutputFileTypes updates the FileTypes field based on actual files produced
func UpdateOutputFileTypes(output *ActionOutput) {
	if len(output.Files) > 0 {
		output.FileTypes = ExtractFileTypes(output.Files)
	}
}