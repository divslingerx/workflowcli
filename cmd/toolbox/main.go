package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tmctoolkit/toolbox/adapters/tui"
	"github.com/tmctoolkit/toolbox/core"
	"github.com/tmctoolkit/toolbox/core/adapter"
	"github.com/tmctoolkit/toolbox/core/registry"
	_ "github.com/tmctoolkit/toolbox/tools/csv"
	_ "github.com/tmctoolkit/toolbox/tools/images"
)

func main() {
	var (
		listTools  = flag.Bool("list", false, "List all available tools")
		toolName   = flag.String("tool", "", "Tool name (CLI mode)")
		actionName = flag.String("action", "", "Action name (CLI mode)")
		inputFile  = flag.String("input", "", "Input JSON file (CLI mode)")
		cliMode    = flag.Bool("cli", false, "Run in CLI mode instead of TUI")
	)

	flag.Parse()

	if *listTools {
		listAllTools()
		return
	}

	// CLI mode if explicitly requested or if tool/action provided
	if *cliMode || (*toolName != "" && *actionName != "") {
		if *toolName == "" || *actionName == "" {
			fmt.Println("CLI Usage: toolbox -cli -tool <tool> -action <action> [-input <file.json>]")
			fmt.Println("           toolbox -list")
			fmt.Println("           toolbox (launches TUI)")
			os.Exit(1)
		}
		runAction(*toolName, *actionName, *inputFile)
		return
	}

	// Default to TUI mode
	launchTUI()
}

func listAllTools() {
	reg := registry.GetRegistry()
	tools := reg.GetAllTools()

	fmt.Println("Available Tools:")
	fmt.Println("================")

	for _, tool := range tools {
		metadata := tool.Metadata()
		fmt.Printf("\n%s (%s)\n", metadata.Name, metadata.Category)
		fmt.Printf("  %s\n", metadata.Description)
		fmt.Println("  Actions:")
		
		for _, action := range tool.Actions() {
			fmt.Printf("    - %s: %s\n", action.Name(), action.Description())
		}
	}
}

func runAction(toolName, actionName, inputFile string) {
	reg := registry.GetRegistry()
	
	tool, found := reg.GetTool(toolName)
	if !found {
		log.Fatalf("Tool '%s' not found", toolName)
	}

	var targetAction core.Action
	for _, action := range tool.Actions() {
		if action.Name() == actionName {
			targetAction = action
			break
		}
	}

	if targetAction == nil {
		log.Fatalf("Action '%s' not found in tool '%s'", actionName, toolName)
	}

	var inputData map[string]any
	if inputFile != "" {
		file, err := os.Open(inputFile)
		if err != nil {
			log.Fatalf("Failed to open input file: %v", err)
		}
		defer file.Close()

		if err := json.NewDecoder(file).Decode(&inputData); err != nil {
			log.Fatalf("Failed to parse input JSON: %v", err)
		}
	} else {
		inputData = make(map[string]any)
	}

	cliAdapter := adapter.NewBaseAdapter("cli")
	result, err := cliAdapter.Execute(targetAction, inputData)
	if err != nil {
		log.Fatalf("Action failed: %v", err)
	}

	output, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(output))
}

func launchTUI() {
	m := tui.NewModel()
	p := tea.NewProgram(m, tea.WithAltScreen())
	
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running TUI: %v\n", err)
		os.Exit(1)
	}
}