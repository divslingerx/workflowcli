package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tmctoolkit/toolbox/core"
)

// WorkflowBuilderModel handles the workflow building process
type WorkflowBuilderModel struct {
	width       int
	height      int
	steps       []WorkflowStep
	currentStep int
	state       BuilderState
	err         error
	
	// For chain prompt
	promptChoice int // 0 = yes, 1 = no
	
	// For review
	selectedStep int
	
	// For save
	workflowName string
	workflowDesc string
}

type BuilderState int

const (
	BuilderStateAction BuilderState = iota
	BuilderStateForm
	BuilderStateChainPrompt
	BuilderStateReview
	BuilderStateExecuting
	BuilderStateSuccess
	BuilderStateFailed
	BuilderStateSave
)

type WorkflowStep struct {
	Tool       core.Tool
	Action     core.Action
	Config     map[string]any
	Status     string // "pending", "configured", "running", "success", "failed"
	Output     *core.ActionOutput
	InputFrom  int // -1 for user input, or index of previous step
}

func (m WorkflowBuilderModel) Init() tea.Cmd {
	return nil
}

func (m WorkflowBuilderModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.state {
	case BuilderStateChainPrompt:
		return m.updateChainPrompt(msg)
	case BuilderStateReview:
		return m.updateReview(msg)
	case BuilderStateExecuting:
		return m.updateExecuting(msg)
	case BuilderStateSuccess:
		return m.updateSuccess(msg)
	case BuilderStateFailed:
		return m.updateFailed(msg)
	}
	return m, nil
}

func (m WorkflowBuilderModel) updateChainPrompt(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "left", "h", "right", "l":
			if m.promptChoice == 0 {
				m.promptChoice = 1
			} else {
				m.promptChoice = 0
			}
		case "enter":
			if m.promptChoice == 0 {
				// Yes - chain more actions
				// Check if last step output is chainable
				lastStep := m.steps[len(m.steps)-1]
				if lastStep.Output != nil && lastStep.Output.Chainable {
					// Go back to action selection with chain mode
					m.state = BuilderStateAction
				} else {
					// Can't chain, go to review
					m.state = BuilderStateReview
				}
			} else {
				// No - go to review
				m.state = BuilderStateReview
				m.selectedStep = 0
			}
		}
	}
	return m, nil
}

func (m WorkflowBuilderModel) updateReview(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selectedStep > 0 {
				m.selectedStep--
			}
		case "down", "j":
			if m.selectedStep < len(m.steps)-1 {
				m.selectedStep++
			}
		case "d", "x":
			// Delete selected step
			if len(m.steps) > 1 && m.selectedStep < len(m.steps) {
				m.steps = append(m.steps[:m.selectedStep], m.steps[m.selectedStep+1:]...)
				if m.selectedStep >= len(m.steps) && m.selectedStep > 0 {
					m.selectedStep--
				}
				// Update InputFrom references
				for i := range m.steps {
					if m.steps[i].InputFrom >= m.selectedStep {
						m.steps[i].InputFrom--
					}
				}
			}
		case "enter":
			// Accept and execute
			m.state = BuilderStateExecuting
			return m, m.executeWorkflow()
		case "esc":
			// Cancel - would go back to main menu
			// For now just return to review
		}
	}
	return m, nil
}

func (m WorkflowBuilderModel) executeWorkflow() tea.Cmd {
	return func() tea.Msg {
		// Build and execute the chain
		chain := core.NewActionChain("Workflow")
		
		for _, step := range m.steps {
			if err := chain.AddStep(step.Tool, step.Action, step.Config); err != nil {
				return workflowErrorMsg{err: err}
			}
		}
		
		ctx := core.NewActionContext()
		deps := core.GetDependencyManager()
		ctx.ApplyOptions(deps.GetDefaultOptions()...)
		
		initialInput := core.ActionInput{
			Data: make(map[string]any),
		}
		
		if err := chain.Execute(ctx, initialInput); err != nil {
			return workflowErrorMsg{err: err}
		}
		
		return workflowSuccessMsg{chain: chain}
	}
}

func (m WorkflowBuilderModel) updateExecuting(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case workflowSuccessMsg:
		m.state = BuilderStateSuccess
		// Store outputs from chain
		for i, output := range msg.chain.Outputs {
			if i < len(m.steps) {
				m.steps[i].Output = &output
				m.steps[i].Status = "success"
			}
		}
	case workflowErrorMsg:
		m.state = BuilderStateFailed
		m.err = msg.err
	}
	return m, nil
}

func (m WorkflowBuilderModel) updateSuccess(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "s":
			// Save workflow
			m.state = BuilderStateSave
		case "enter", "esc":
			// Done - go back to main
		}
	}
	return m, nil
}

func (m WorkflowBuilderModel) updateFailed(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "r":
			// Retry - go back to review to adjust
			m.state = BuilderStateReview
		case "esc":
			// Cancel - don't save
		}
	}
	return m, nil
}

func (m WorkflowBuilderModel) View() string {
	switch m.state {
	case BuilderStateChainPrompt:
		return m.viewChainPrompt()
	case BuilderStateReview:
		return m.viewReview()
	case BuilderStateExecuting:
		return m.viewExecuting()
	case BuilderStateSuccess:
		return m.viewSuccess()
	case BuilderStateFailed:
		return m.viewFailed()
	default:
		return "Unknown state"
	}
}

func (m WorkflowBuilderModel) viewChainPrompt() string {
	var content []string
	
	lastStep := m.steps[len(m.steps)-1]
	content = append(content, titleStyle.Render("Action Completed"))
	content = append(content, "")
	content = append(content, fmt.Sprintf("✅ %s - %s", lastStep.Tool.Metadata().Name, lastStep.Action.Name()))
	
	if lastStep.Output != nil && lastStep.Output.Chainable {
		fileTypes := strings.Join(lastStep.Output.FileTypes, ", ")
		content = append(content, fmt.Sprintf("Output: %s files", fileTypes))
		content = append(content, "")
		content = append(content, "Would you like to chain another action?")
	} else {
		content = append(content, "")
		content = append(content, "This action's output cannot be chained.")
		content = append(content, "Would you like to add another independent action?")
	}
	
	content = append(content, "")
	
	yesStyle := normalItemStyle
	noStyle := normalItemStyle
	if m.promptChoice == 0 {
		yesStyle = selectedItemStyle
	} else {
		noStyle = selectedItemStyle
	}
	
	choices := lipgloss.JoinHorizontal(lipgloss.Left,
		yesStyle.Render("  Yes  "),
		"    ",
		noStyle.Render("  No  "),
	)
	content = append(content, choices)
	
	return contentStyle.Render(strings.Join(content, "\n"))
}

func (m WorkflowBuilderModel) viewReview() string {
	var content []string
	
	content = append(content, titleStyle.Render("📋 Review Workflow"))
	content = append(content, "")
	content = append(content, descriptionStyle.Render("Review your workflow steps. Press Enter to execute."))
	content = append(content, "")
	
	for i, step := range m.steps {
		prefix := "  "
		if i == m.selectedStep {
			prefix = "▶ "
		}
		
		stepLine := fmt.Sprintf("%s%d. %s → %s", prefix, i+1, step.Tool.Metadata().Name, step.Action.Name())
		
		if i == m.selectedStep {
			content = append(content, selectedItemStyle.Render(stepLine))
			// Show config details
			if len(step.Config) > 0 {
				for k, v := range step.Config {
					content = append(content, descriptionStyle.Copy().MarginLeft(5).Render(fmt.Sprintf("%s: %v", k, v)))
				}
			}
		} else {
			content = append(content, normalItemStyle.Render(stepLine))
		}
		
		// Show chain indicator
		if i > 0 && step.InputFrom >= 0 {
			content = append(content, descriptionStyle.Copy().MarginLeft(3).Render("↳ Uses output from previous step"))
		}
		
		content = append(content, "")
	}
	
	content = append(content, "")
	content = append(content, helpStyle.Render("Enter: Execute • d/x: Delete step • ↑/↓: Navigate • Esc: Cancel"))
	
	return contentStyle.Render(strings.Join(content, "\n"))
}

func (m WorkflowBuilderModel) viewExecuting() string {
	return contentStyle.Render(
		lipgloss.JoinVertical(lipgloss.Center,
			titleStyle.Render("⚙️ Executing Workflow"),
			"",
			"Running steps...",
			"",
			fmt.Sprintf("Step %d of %d", m.currentStep+1, len(m.steps)),
		),
	)
}

func (m WorkflowBuilderModel) viewSuccess() string {
	var content []string
	
	content = append(content, titleStyle.Copy().Foreground(successColor).Render("✅ Workflow Completed Successfully!"))
	content = append(content, "")
	
	for _, step := range m.steps {
		status := "✓"
		if step.Status != "success" {
			status = "○"
		}
		content = append(content, fmt.Sprintf("%s %s → %s", status, step.Tool.Metadata().Name, step.Action.Name()))
		
		if step.Output != nil && len(step.Output.Files) > 0 {
			content = append(content, descriptionStyle.Copy().MarginLeft(3).Render(fmt.Sprintf("Generated %d files", len(step.Output.Files))))
		}
	}
	
	content = append(content, "")
	content = append(content, helpStyle.Render("Press 's' to save this workflow for reuse • Enter/Esc to finish"))
	
	return contentStyle.Render(strings.Join(content, "\n"))
}

func (m WorkflowBuilderModel) viewFailed() string {
	var content []string
	
	content = append(content, titleStyle.Copy().Foreground(errorColor).Render("❌ Workflow Failed"))
	content = append(content, "")
	
	if m.err != nil {
		content = append(content, fmt.Sprintf("Error: %v", m.err))
		content = append(content, "")
	}
	
	for _, step := range m.steps {
		status := "○"
		if step.Status == "success" {
			status = "✓"
		} else if step.Status == "failed" {
			status = "✗"
		}
		
		stepLine := fmt.Sprintf("%s %s → %s", status, step.Tool.Metadata().Name, step.Action.Name())
		
		if step.Status == "failed" {
			content = append(content, errorStyle.Render(stepLine))
		} else {
			content = append(content, stepLine)
		}
	}
	
	content = append(content, "")
	content = append(content, helpStyle.Render("Press 'r' to retry with different values • Esc to cancel"))
	
	return contentStyle.Render(strings.Join(content, "\n"))
}

type workflowSuccessMsg struct {
	chain *core.ActionChain
}

type workflowErrorMsg struct {
	err error
}