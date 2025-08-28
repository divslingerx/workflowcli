package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/tmctoolkit/toolbox/core"
)

var (
	// Colors
	primaryColor   = lipgloss.Color("86")
	secondaryColor = lipgloss.Color("241")
	accentColor    = lipgloss.Color("212")
	errorColor     = lipgloss.Color("196")
	successColor   = lipgloss.Color("42")

	// Tab styles
	activeTabStyle = lipgloss.NewStyle().
			Background(primaryColor).
			Foreground(lipgloss.Color("230")).
			Padding(0, 2).
			Bold(true)

	inactiveTabStyle = lipgloss.NewStyle().
			Background(secondaryColor).
			Foreground(lipgloss.Color("252")).
			Padding(0, 2)

	tabGapStyle = lipgloss.NewStyle().
			Background(secondaryColor).
			Foreground(secondaryColor)

	// Sidebar styles
	sidebarStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(secondaryColor).
			Padding(1, 2).
			Width(25)

	categoryStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true).
			MarginBottom(1)

	selectedItemStyle = lipgloss.NewStyle().
			Background(primaryColor).
			Foreground(lipgloss.Color("230")).
			Padding(0, 1).
			Bold(true)

	normalItemStyle = lipgloss.NewStyle().
			Padding(0, 1)

	// Content area styles
	contentStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(secondaryColor).
			Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			MarginBottom(1)

	descriptionStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			MarginBottom(1)

	// Form styles
	labelStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			MarginBottom(1)

	inputStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(secondaryColor).
			Padding(0, 1)

	focusedInputStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(primaryColor).
			Padding(0, 1)

	// Result styles
	resultStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(successColor).
			Padding(1, 2)

	errorStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(errorColor).
			Padding(1, 2)

	helpStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Italic(true)
)

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	var content string

	// Render tabs
	tabs := m.renderTabs()

	// Render main content based on state
	switch m.state {
	case stateActions:
		content = m.renderActions()
	case stateForm:
		content = m.renderForm()
	case stateResult:
		content = m.renderResult()
	case stateRunning:
		content = m.renderRunning()
	}

	// Combine tabs and content
	return lipgloss.JoinVertical(lipgloss.Top,
		tabs,
		content,
		m.renderHelp(),
	)
}

func (m Model) renderTabs() string {
	var tabs []string

	actionsTab := "Actions"
	runningTab := "Running"
	
	if len(m.runningTasks) > 0 {
		runningTab = fmt.Sprintf("Running (%d)", len(m.runningTasks))
	}

	if m.activeTab == tabActions {
		tabs = append(tabs, activeTabStyle.Render(actionsTab))
		tabs = append(tabs, inactiveTabStyle.Render(runningTab))
	} else {
		tabs = append(tabs, inactiveTabStyle.Render(actionsTab))
		tabs = append(tabs, activeTabStyle.Render(runningTab))
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	gap := tabGapStyle.Render(strings.Repeat(" ", max(0, m.width-lipgloss.Width(row)-2)))
	return lipgloss.JoinHorizontal(lipgloss.Bottom, row, gap)
}

func (m Model) renderActions() string {
	// Render sidebar with categories and tools
	sidebar := m.renderSidebar()

	// Render action list
	actionList := m.renderActionList()

	// Calculate widths
	sidebarWidth := 25
	contentWidth := m.width - sidebarWidth - 4

	// Style the content area
	styledContent := contentStyle.Copy().Width(contentWidth).Height(m.height - 6).Render(actionList)

	// Join sidebar and content horizontally
	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, styledContent)
}

func (m Model) renderSidebar() string {
	var items []string

	// Current category
	if m.selectedCat < len(m.categories) {
		items = append(items, categoryStyle.Render(m.categories[m.selectedCat]))
	}

	// Tools in category
	for i, tool := range m.tools {
		metadata := tool.Metadata()
		item := fmt.Sprintf("📦 %s", metadata.Name)
		if i == m.selectedTool {
			items = append(items, selectedItemStyle.Render(item))
		} else {
			items = append(items, normalItemStyle.Render(item))
		}
	}

	content := strings.Join(items, "\n")
	return sidebarStyle.Copy().Height(m.height - 6).Render(content)
}

func (m Model) renderActionList() string {
	if m.selectedTool >= len(m.tools) {
		return "No tool selected"
	}

	tool := m.tools[m.selectedTool]
	metadata := tool.Metadata()

	var content []string
	
	// Show chain mode indicator
	if m.chainMode && m.lastOutput != nil {
		fileTypes := strings.Join(m.lastOutput.FileTypes, ", ")
		if fileTypes == "" {
			fileTypes = "unknown"
		}
		chainIndicator := fmt.Sprintf("🔗 Chain Mode: Using output from previous action")
		content = append(content, titleStyle.Copy().Foreground(accentColor).Render(chainIndicator))
		content = append(content, descriptionStyle.Render(fmt.Sprintf("Output files: %s | Showing only compatible actions", fileTypes)))
		content = append(content, "")
	}
	
	content = append(content, titleStyle.Render(metadata.Name))
	content = append(content, descriptionStyle.Render(metadata.Description))
	content = append(content, "")
	content = append(content, titleStyle.Copy().Underline(true).Render("Actions:"))
	content = append(content, "")

	if len(m.actions) == 0 && m.chainMode {
		content = append(content, descriptionStyle.Render("No compatible actions found for the output files."))
		content = append(content, helpStyle.Render("Press ESC to exit chain mode and see all actions."))
		return strings.Join(content, "\n")
	}

	for i, action := range m.actions {
		prefix := "  "
		if i == m.selectedAction {
			prefix = "▶ "
		}
		
		actionStr := fmt.Sprintf("%s%s", prefix, action.Name())
		if i == m.selectedAction {
			actionStr = selectedItemStyle.Render(actionStr)
			content = append(content, actionStr)
			content = append(content, descriptionStyle.Copy().MarginLeft(4).Render(action.Description()))
		} else {
			content = append(content, normalItemStyle.Render(actionStr))
		}
	}

	return strings.Join(content, "\n")
}

func (m Model) renderForm() string {
	if m.currentAction == nil {
		return "No action selected"
	}

	var content []string
	content = append(content, titleStyle.Render(m.currentAction.Name()))
	content = append(content, descriptionStyle.Render(m.currentAction.Description()))
	content = append(content, "")

	for i, label := range m.formLabels {
		content = append(content, labelStyle.Render(label))
		if i < len(m.formInputs) {
			if i == m.formFocused {
				content = append(content, focusedInputStyle.Render(m.formInputs[i].View()))
			} else {
				content = append(content, inputStyle.Render(m.formInputs[i].View()))
			}
		}
		content = append(content, "")
	}

	formContent := strings.Join(content, "\n")
	width := min(80, m.width-4)
	return contentStyle.Copy().Width(width).Render(formContent)
}

func (m Model) renderResult() string {
	var content []string

	if m.err != nil {
		content = append(content, titleStyle.Copy().Foreground(errorColor).Render("❌ Action Failed"))
		content = append(content, "")
		content = append(content, fmt.Sprintf("Error: %v", m.err))
	} else {
		content = append(content, titleStyle.Copy().Foreground(successColor).Render("✅ Action Completed"))
		content = append(content, "")
		
		if len(m.result.Files) > 0 {
			content = append(content, titleStyle.Render("Generated Files:"))
			for _, file := range m.result.Files {
				content = append(content, fmt.Sprintf("  📄 %s", file))
			}
			content = append(content, "")
		}

		if len(m.result.Data) > 0 {
			content = append(content, titleStyle.Render("Results:"))
			for key, value := range m.result.Data {
				content = append(content, fmt.Sprintf("  %s: %v", key, value))
			}
			content = append(content, "")
		}

		if len(m.result.Logs) > 0 {
			content = append(content, titleStyle.Render("Logs:"))
			content = append(content, strings.Join(m.result.Logs, "\n"))
		}
		
		// Show chaining option if available
		if m.result.Chainable && m.err == nil {
			content = append(content, "")
			content = append(content, "")
			fileTypes := strings.Join(m.result.FileTypes, ", ")
			if fileTypes == "" && len(m.result.Files) > 0 {
				// Extract file types from actual files if not set
				m.result.FileTypes = core.ExtractFileTypes(m.result.Files)
				fileTypes = strings.Join(m.result.FileTypes, ", ")
			}
			chainMsg := fmt.Sprintf("🔗 Output files: %s (chainable)", fileTypes)
			content = append(content, titleStyle.Copy().Foreground(accentColor).Render(chainMsg))
			content = append(content, helpStyle.Render("Press 'c' to chain another action with this output"))
		}
	}

	resultContent := strings.Join(content, "\n")
	
	if m.err != nil {
		return errorStyle.Copy().Width(min(80, m.width-4)).Render(resultContent)
	}
	return resultStyle.Copy().Width(min(80, m.width-4)).Render(resultContent)
}

func (m Model) renderRunning() string {
	if len(m.runningTasks) == 0 {
		return contentStyle.Copy().Width(m.width-4).Height(m.height-6).Render(
			lipgloss.JoinVertical(lipgloss.Center,
				titleStyle.Render("No Running Tasks"),
				descriptionStyle.Render("Long-running tasks will appear here"),
			),
		)
	}

	var content []string
	content = append(content, titleStyle.Render("Running Tasks"))
	content = append(content, "")

	for i, task := range m.runningTasks {
		prefix := "  "
		if i == m.selectedTask {
			prefix = "▶ "
		}

		duration := time.Since(task.StartTime).Round(time.Second)
		taskStr := fmt.Sprintf("%s[%s] %s - %s (%v)", prefix, task.ID[:8], task.Tool, task.Action, duration)
		
		if i == m.selectedTask {
			content = append(content, selectedItemStyle.Render(taskStr))
			content = append(content, descriptionStyle.Copy().MarginLeft(4).Render("Status: "+task.Status))
			if len(task.Logs) > 0 {
				lastLog := task.Logs[len(task.Logs)-1]
				content = append(content, descriptionStyle.Copy().MarginLeft(4).Render("Last: "+lastLog))
			}
		} else {
			content = append(content, normalItemStyle.Render(taskStr))
		}
		content = append(content, "")
	}

	return contentStyle.Copy().Width(m.width-4).Height(m.height-6).Render(strings.Join(content, "\n"))
}

func (m Model) renderHelp() string {
	var help []string
	
	switch m.state {
	case stateActions:
		help = []string{
			"↑/↓: Navigate actions",
			"←/→: Switch categories", 
			"PgUp/PgDn: Switch tools",
			"Enter: Select",
			"Tab: Running tasks",
		}
		if m.chainMode {
			help = append(help, "ESC: Exit chain mode")
		}
		help = append(help, "q: Quit")
	case stateForm:
		help = []string{
			"Tab/↑/↓: Navigate fields",
			"Enter: Submit",
			"Ctrl+Enter: Submit",
			"Esc: Cancel",
		}
	case stateResult:
		help = []string{
			"Enter/Esc: Back to actions",
		}
	case stateRunning:
		help = []string{
			"↑/↓: Navigate tasks",
			"Enter: View details",
			"x: Stop task",
			"Tab: Back to actions",
			"q: Quit",
		}
	}

	return helpStyle.Render(strings.Join(help, " • "))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}