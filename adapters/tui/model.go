package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tmctoolkit/toolbox/core"
	"github.com/tmctoolkit/toolbox/core/adapter"
	"github.com/tmctoolkit/toolbox/core/registry"
)

type sessionState int

const (
	stateActions sessionState = iota
	stateRunning
	stateForm
	stateResult
	stateChainBuilder
	stateChainReview
	stateWorkflowExecution
	stateWorkflowSave
	stateWorkflowList
)

type tab int

const (
	tabActions tab = iota
	tabRunning
)

type runningTask struct {
	ID        string
	Tool      string
	Action    string
	StartTime time.Time
	Status    string
	Logs      []string
}

type Model struct {
	adapter        *adapter.BaseAdapter
	width          int
	height         int
	state          sessionState
	activeTab      tab
	categories     []string
	selectedCat    int
	tools          []core.Tool
	selectedTool   int
	actions        []core.Action
	selectedAction int
	currentAction  core.Action
	currentTool    core.Tool
	formInputs     []textinput.Model
	formLabels     []string
	formFocused    int
	result         core.ActionOutput
	lastOutput     *core.ActionOutput  // Store last output for chaining
	runningTasks   []runningTask
	selectedTask   int
	spinner        spinner.Model
	viewport       viewport.Model
	list           list.Model
	chain          *core.ActionChain    // Current chain being built
	chainMode      bool                 // Whether we're in chain mode
	chainSteps     []chainBuildStep     // Steps for the workflow being built
	selectedStep   int                  // Selected step in review
	workflows      []*core.Workflow     // Saved workflows
	workflowMgr    *core.WorkflowManager
	outputPath     string               // Output directory for current run
	err            error
}

// chainBuildStep represents a step being built for the workflow
type chainBuildStep struct {
	Tool   core.Tool
	Action core.Action
	Config map[string]any
	Status string // "pending", "configured", "running", "success", "failed"
}

func NewModel() Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := Model{
		adapter:      adapter.NewBaseAdapter("TUI"),
		state:        stateActions,
		activeTab:    tabActions,
		spinner:      s,
		runningTasks: []runningTask{},
		chainSteps:   []chainBuildStep{},
		workflowMgr:  core.NewWorkflowManager("config"),
		outputPath:   core.GetDefaultOutputPath(),
	}

	m.loadTools()
	return m
}

func (m *Model) loadTools() {
	reg := registry.GetRegistry()
	m.categories = reg.GetCategories()
	if len(m.categories) > 0 {
		m.tools = reg.GetToolsByCategory(m.categories[0])
		if len(m.tools) > 0 {
			m.loadActions()
		}
	}
}

func (m *Model) loadActions() {
	if m.selectedTool >= len(m.tools) {
		return
	}
	
	allActions := m.tools[m.selectedTool].Actions()
	
	// If in chain mode with a previous output, filter compatible actions
	if m.chainMode && m.lastOutput != nil {
		var compatibleActions []core.Action
		for _, action := range allActions {
			if core.CanChainActions(*m.lastOutput, action) {
				compatibleActions = append(compatibleActions, action)
			}
		}
		m.actions = compatibleActions
	} else {
		m.actions = allActions
	}
	
	// Reset selection if needed
	if m.selectedAction >= len(m.actions) {
		m.selectedAction = 0
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		tea.EnterAltScreen,
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.state == stateActions || m.state == stateRunning {
				return m, tea.Quit
			}
		case "tab":
			if m.state == stateActions || m.state == stateRunning {
				if m.activeTab == tabActions {
					m.activeTab = tabRunning
					m.state = stateRunning
				} else {
					m.activeTab = tabActions
					m.state = stateActions
				}
			}
		case "esc":
			if m.state == stateForm || m.state == stateResult {
				m.state = stateActions
				m.formInputs = nil
				m.formLabels = nil
			} else if m.state == stateActions && m.chainMode {
				// Exit chain mode
				m.chainMode = false
				m.lastOutput = nil
				m.loadActions()
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewport = viewport.New(m.width-30, m.height-10)
		return m, nil

	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	switch m.state {
	case stateActions:
		return m.updateActions(msg)
	case stateForm:
		return m.updateForm(msg)
	case stateResult:
		return m.updateResult(msg)
	case stateRunning:
		return m.updateRunning(msg)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) updateActions(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selectedAction > 0 {
				m.selectedAction--
			}
		case "down", "j":
			if m.selectedAction < len(m.actions)-1 {
				m.selectedAction++
			}
		case "left", "h":
			if m.selectedCat > 0 {
				m.selectedCat--
				m.tools = registry.GetRegistry().GetToolsByCategory(m.categories[m.selectedCat])
				m.selectedTool = 0
				m.loadActions()
			}
		case "right", "l":
			if m.selectedCat < len(m.categories)-1 {
				m.selectedCat++
				m.tools = registry.GetRegistry().GetToolsByCategory(m.categories[m.selectedCat])
				m.selectedTool = 0
				m.loadActions()
			}
		case "enter":
			if m.selectedAction < len(m.actions) {
				m.currentAction = m.actions[m.selectedAction]
				m.currentTool = m.tools[m.selectedTool]
				m.state = stateForm
				m.initForm()
			}
		case "pgup":
			if m.selectedTool > 0 {
				m.selectedTool--
				m.loadActions()
			}
		case "pgdown":
			if m.selectedTool < len(m.tools)-1 {
				m.selectedTool++
				m.loadActions()
			}
		}
	}
	return m, nil
}

func (m *Model) initForm() {
	config := m.currentAction.Config()
	schema, ok := config.Schema["properties"].(map[string]any)
	if !ok {
		return
	}

	m.formInputs = []textinput.Model{}
	m.formLabels = []string{}

	for key, prop := range schema {
		propMap, ok := prop.(map[string]any)
		if !ok {
			continue
		}

		ti := textinput.New()
		ti.Placeholder = fmt.Sprintf("Enter %s", key)
		ti.CharLimit = 256

		if desc, ok := propMap["description"].(string); ok {
			m.formLabels = append(m.formLabels, fmt.Sprintf("%s (%s)", key, desc))
		} else {
			m.formLabels = append(m.formLabels, key)
		}

		if m.formFocused == len(m.formInputs) {
			ti.Focus()
		}

		m.formInputs = append(m.formInputs, ti)
	}

	if len(m.formInputs) > 0 {
		m.formInputs[0].Focus()
		m.formFocused = 0
	}
}

func (m Model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			if m.formFocused < len(m.formInputs)-1 {
				m.formInputs[m.formFocused].Blur()
				m.formFocused++
				m.formInputs[m.formFocused].Focus()
			}
		case "shift+tab", "up":
			if m.formFocused > 0 {
				m.formInputs[m.formFocused].Blur()
				m.formFocused--
				m.formInputs[m.formFocused].Focus()
			}
		case "enter":
			if m.formFocused == len(m.formInputs)-1 {
				return m.executeAction()
			}
		case "ctrl+enter":
			return m.executeAction()
		}
	}

	if m.formFocused < len(m.formInputs) {
		var cmd tea.Cmd
		m.formInputs[m.formFocused], cmd = m.formInputs[m.formFocused].Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) executeAction() (tea.Model, tea.Cmd) {
	input := make(map[string]any)
	config := m.currentAction.Config()
	schema, _ := config.Schema["properties"].(map[string]any)
	
	i := 0
	for key := range schema {
		if i < len(m.formInputs) {
			value := m.formInputs[i].Value()
			if value != "" {
				input[key] = value
			}
			i++
		}
	}

	// Add step to workflow chain
	step := chainBuildStep{
		Tool:   m.currentTool,
		Action: m.currentAction,
		Config: input,
		Status: "configured",
	}
	m.chainSteps = append(m.chainSteps, step)

	// Ask if user wants to chain more actions
	m.state = stateChainPrompt
	return m, nil
}

// State for asking user if they want to chain more actions
const (
	stateChainPrompt sessionState = iota + 100
)

type actionCompleteMsg struct {
	output core.ActionOutput
	err    error
}

func (m Model) updateResult(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case actionCompleteMsg:
		m.result = msg.output
		m.err = msg.err
		m.state = stateResult
		
		// Store output if chainable
		if m.result.Chainable {
			m.lastOutput = &m.result
		}
		
		content := strings.Join(m.result.Logs, "\n")
		if m.err != nil {
			content = fmt.Sprintf("Error: %v\n\n%s", m.err, content)
		}
		m.viewport.SetContent(content)
		
	case tea.KeyMsg:
		switch msg.String() {
		case "enter", "esc":
			m.state = stateActions
			m.formInputs = nil
			m.formLabels = nil
		case "c":
			// Chain another action if output is chainable
			if m.result.Chainable && m.err == nil {
				m.chainMode = true
				m.state = stateActions
				m.formInputs = nil
				m.formLabels = nil
			}
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m Model) updateRunning(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selectedTask > 0 {
				m.selectedTask--
			}
		case "down", "j":
			if m.selectedTask < len(m.runningTasks)-1 {
				m.selectedTask++
			}
		case "enter":
			// View task details
		case "x":
			// Stop task
			if m.selectedTask < len(m.runningTasks) {
				m.runningTasks = append(m.runningTasks[:m.selectedTask], m.runningTasks[m.selectedTask+1:]...)
				if m.selectedTask >= len(m.runningTasks) && m.selectedTask > 0 {
					m.selectedTask--
				}
			}
		}
	}
	return m, nil
}