package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Workflow represents a saved chain of actions that can be rerun
type Workflow struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	CreatedAt   time.Time       `json:"created_at"`
	LastRun     *time.Time      `json:"last_run,omitempty"`
	RunCount    int             `json:"run_count"`
	Steps       []WorkflowStep  `json:"steps"`
	OutputPath  string          `json:"output_path,omitempty"`
}

// WorkflowStep represents a single step in a workflow
type WorkflowStep struct {
	ToolName   string         `json:"tool_name"`
	ActionName string         `json:"action_name"`
	Config     map[string]any `json:"config"`
	InputMode  InputMode      `json:"input_mode"`
}

// WorkflowManager handles saving and loading workflows
type WorkflowManager struct {
	workflowDir string
}

func NewWorkflowManager(baseDir string) *WorkflowManager {
	workflowDir := filepath.Join(baseDir, "workflows")
	os.MkdirAll(workflowDir, 0755)
	return &WorkflowManager{
		workflowDir: workflowDir,
	}
}

// SaveWorkflow saves a workflow to disk
func (wm *WorkflowManager) SaveWorkflow(workflow *Workflow) error {
	if workflow.ID == "" {
		workflow.ID = fmt.Sprintf("workflow_%d", time.Now().Unix())
	}
	if workflow.CreatedAt.IsZero() {
		workflow.CreatedAt = time.Now()
	}

	filename := filepath.Join(wm.workflowDir, workflow.ID+".json")
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create workflow file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(workflow); err != nil {
		return fmt.Errorf("failed to encode workflow: %w", err)
	}

	return nil
}

// LoadWorkflow loads a workflow by ID
func (wm *WorkflowManager) LoadWorkflow(id string) (*Workflow, error) {
	filename := filepath.Join(wm.workflowDir, id+".json")
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open workflow file: %w", err)
	}
	defer file.Close()

	var workflow Workflow
	if err := json.NewDecoder(file).Decode(&workflow); err != nil {
		return nil, fmt.Errorf("failed to decode workflow: %w", err)
	}

	return &workflow, nil
}

// ListWorkflows returns all saved workflows
func (wm *WorkflowManager) ListWorkflows() ([]*Workflow, error) {
	entries, err := os.ReadDir(wm.workflowDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read workflow directory: %w", err)
	}

	var workflows []*Workflow
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		id := strings.TrimSuffix(entry.Name(), ".json")
		workflow, err := wm.LoadWorkflow(id)
		if err != nil {
			// Skip invalid workflow files
			continue
		}
		workflows = append(workflows, workflow)
	}

	return workflows, nil
}

// DeleteWorkflow removes a workflow
func (wm *WorkflowManager) DeleteWorkflow(id string) error {
	filename := filepath.Join(wm.workflowDir, id+".json")
	return os.Remove(filename)
}

// UpdateLastRun updates the last run time and count for a workflow
func (wm *WorkflowManager) UpdateLastRun(id string) error {
	workflow, err := wm.LoadWorkflow(id)
	if err != nil {
		return err
	}

	now := time.Now()
	workflow.LastRun = &now
	workflow.RunCount++

	return wm.SaveWorkflow(workflow)
}

// ConvertChainToWorkflow converts an ActionChain to a Workflow
func ConvertChainToWorkflow(chain *ActionChain, name, description string) *Workflow {
	workflow := &Workflow{
		ID:          fmt.Sprintf("workflow_%d", time.Now().Unix()),
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
		Steps:       make([]WorkflowStep, 0, len(chain.Steps)),
	}

	for _, step := range chain.Steps {
		workflowStep := WorkflowStep{
			ToolName:   step.Tool.Metadata().Name,
			ActionName: step.Action.Name(),
			Config:     step.Config,
			InputMode:  step.InputMode,
		}
		workflow.Steps = append(workflow.Steps, workflowStep)
	}

	return workflow
}

// BuildChainFromWorkflow creates an ActionChain from a Workflow
// Note: This requires access to the registry to look up tools/actions
func BuildChainFromWorkflow(workflow *Workflow, registry Registry) (*ActionChain, error) {
	chain := NewActionChain(workflow.Name)
	
	for _, step := range workflow.Steps {
		tool, found := registry.GetTool(step.ToolName)
		if !found {
			return nil, fmt.Errorf("tool '%s' not found", step.ToolName)
		}

		var action Action
		for _, a := range tool.Actions() {
			if a.Name() == step.ActionName {
				action = a
				break
			}
		}

		if action == nil {
			return nil, fmt.Errorf("action '%s' not found in tool '%s'", step.ActionName, step.ToolName)
		}

		if err := chain.AddStep(tool, action, step.Config); err != nil {
			return nil, fmt.Errorf("failed to add step: %w", err)
		}
	}

	return chain, nil
}

// Registry interface for workflow building
type Registry interface {
	GetTool(name string) (Tool, bool)
}

// GetDefaultOutputPath returns the default output path for today
func GetDefaultOutputPath() string {
	today := time.Now().Format("2006_01_02")
	return filepath.Join("output", today)
}