package core

import (
	"fmt"
	"sync"
	"time"
)

type ChainMode string

const (
	ChainModeTransform ChainMode = "transform" // Each step transforms the output of the previous
	ChainModePipeline  ChainMode = "pipeline"  // All steps use the same initial input
	ChainModeParallel  ChainMode = "parallel"  // Steps run in parallel with same input
)

type ChainStep struct {
	Tool       Tool
	Action     Action
	Config     map[string]any
	InputFrom  *int      // Index of previous step to use output from (-1 for user input)
	InputMode  InputMode // How this step receives its input
}

type InputMode string

const (
	InputModeInitial  InputMode = "initial"  // Use the initial user input
	InputModePrevious InputMode = "previous" // Use output from previous step
	InputModeMerged   InputMode = "merged"   // Merge initial input with config
)

type ActionChain struct {
	ID          string
	Name        string
	Mode        ChainMode
	Steps       []ChainStep
	CurrentStep int
	Status      string // "pending", "running", "completed", "failed"
	Outputs     []ActionOutput
	InitialInput ActionInput
	mu          sync.RWMutex
}

func NewActionChain(name string) *ActionChain {
	return &ActionChain{
		ID:          fmt.Sprintf("chain_%d", time.Now().Unix()),
		Name:        name,
		Steps:       []ChainStep{},
		CurrentStep: -1,
		Status:      "pending",
		Outputs:     []ActionOutput{},
	}
}

func (c *ActionChain) AddStep(tool Tool, action Action, config map[string]any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// If this is not the first step, validate compatibility
	if len(c.Steps) > 0 {
		prevStep := c.Steps[len(c.Steps)-1]
		prevConfig := prevStep.Action.Config()

		// Check if previous action is chainable
		if !prevConfig.Chainable {
			return fmt.Errorf("previous action '%s' does not support chaining", prevStep.Action.Name())
		}

		// TODO: Check file type compatibility between actions
		// This would use AcceptedFiles and OutputFiles from configs
	}

	inputFrom := len(c.Steps) - 1
	step := ChainStep{
		Tool:      tool,
		Action:    action,
		Config:    config,
		InputFrom: &inputFrom,
	}

	c.Steps = append(c.Steps, step)
	return nil
}

func (c *ActionChain) RemoveStep(index int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if index < 0 || index >= len(c.Steps) {
		return fmt.Errorf("invalid step index")
	}

	// Update InputFrom references for subsequent steps
	c.Steps = append(c.Steps[:index], c.Steps[index+1:]...)
	for i := index; i < len(c.Steps); i++ {
		if c.Steps[i].InputFrom != nil && *c.Steps[i].InputFrom >= index {
			*c.Steps[i].InputFrom--
		}
	}

	return nil
}

func (c *ActionChain) CanChainAction(action Action, afterIndex int) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if afterIndex < 0 || afterIndex >= len(c.Steps) {
		return false
	}

	prevStep := c.Steps[afterIndex]
	prevConfig := prevStep.Action.Config()

	// Check if previous action is chainable
	if !prevConfig.Chainable {
		return false
	}

	// TODO: Check file type compatibility
	// Would need to track output from previous step execution
	// For now, assume compatible if chainable
	return true
}

func (c *ActionChain) GetCompatibleActions(afterIndex int) []Action {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if afterIndex < 0 || afterIndex >= len(c.Steps) {
		return []Action{}
	}

	prevStep := c.Steps[afterIndex]
	prevConfig := prevStep.Action.Config()

	if !prevConfig.Chainable {
		return []Action{}
	}

	var compatible []Action
	// TODO: Import registry properly - for now return empty
	// This would need registry access to get all tools
	// Would iterate through all tools and actions to find compatible ones
	
	return compatible
}

func (c *ActionChain) Execute(ctx *ActionContext, initialInput ActionInput) error {
	c.mu.Lock()
	c.Status = "running"
	c.CurrentStep = 0
	c.mu.Unlock()

	for i, step := range c.Steps {
		c.mu.Lock()
		c.CurrentStep = i
		c.mu.Unlock()

		var input ActionInput
		
		// Determine input source
		if step.InputFrom == nil || *step.InputFrom == -1 {
			// Use initial user input
			input = initialInput
		} else if *step.InputFrom < len(c.Outputs) {
			// Use output from previous step
			prevOutput := c.Outputs[*step.InputFrom]
			input = ActionInput{
				Data: map[string]any{
					"inputFiles": prevOutput.Files,
					// Merge any additional data from previous output
				},
			}
			
			// Merge with step config
			for k, v := range step.Config {
				input.Data[k] = v
			}
		}

		// Execute the action
		output := &ActionOutput{
			Data:  make(map[string]any),
			Files: []string{},
			Logs:  []string{},
		}

		ctx.Logger.Info("Executing step %d: %s - %s", i+1, step.Tool.Metadata().Name, step.Action.Name())
		
		opts := ctx.GetOptions()
		if err := step.Action.Run(input, output, opts...); err != nil {
			c.mu.Lock()
			c.Status = "failed"
			c.mu.Unlock()
			return fmt.Errorf("step %d failed: %w", i+1, err)
		}

		// Set chainable info on output
		actionConfig := step.Action.Config()
		output.Chainable = actionConfig.Chainable
		// Extract file types from the actual files produced
		UpdateOutputFileTypes(output)

		c.mu.Lock()
		c.Outputs = append(c.Outputs, *output)
		c.mu.Unlock()
	}

	c.mu.Lock()
	c.Status = "completed"
	c.mu.Unlock()

	return nil
}

func (c *ActionChain) GetStatus() (status string, currentStep int, totalSteps int) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Status, c.CurrentStep + 1, len(c.Steps)
}

func (c *ActionChain) GetLastOutput() *ActionOutput {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	if len(c.Outputs) > 0 {
		return &c.Outputs[len(c.Outputs)-1]
	}
	return nil
}

// ChainBuilder provides a fluent interface for building chains
type ChainBuilder struct {
	chain *ActionChain
	err   error
}

func NewChainBuilder(name string) *ChainBuilder {
	return &ChainBuilder{
		chain: NewActionChain(name),
	}
}

func (b *ChainBuilder) AddStep(tool Tool, action Action, config map[string]any) *ChainBuilder {
	if b.err != nil {
		return b
	}
	
	b.err = b.chain.AddStep(tool, action, config)
	return b
}

func (b *ChainBuilder) Build() (*ActionChain, error) {
	if b.err != nil {
		return nil, b.err
	}
	
	if len(b.chain.Steps) == 0 {
		return nil, fmt.Errorf("chain must have at least one step")
	}
	
	return b.chain, nil
}