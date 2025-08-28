package rest

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/tmctoolkit/toolbox/core"
	"github.com/tmctoolkit/toolbox/core/adapter"
	"github.com/tmctoolkit/toolbox/core/registry"
)

type RESTAdapter struct {
	*adapter.BaseAdapter
}

func NewRESTAdapter() *RESTAdapter {
	return &RESTAdapter{
		BaseAdapter: adapter.NewBaseAdapter("REST"),
	}
}

func (r *RESTAdapter) StartServer(port string) error {
	http.HandleFunc("/api/tools", r.handleListTools)
	http.HandleFunc("/api/execute", r.handleExecute)
	http.HandleFunc("/health", r.handleHealth)

	fmt.Printf("REST API server starting on port %s\n", port)
	return http.ListenAndServe(":"+port, nil)
}

func (r *RESTAdapter) handleHealth(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"adapter": "REST",
	})
}

func (r *RESTAdapter) handleListTools(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reg := registry.GetRegistry()
	tools := reg.GetAllTools()
	
	response := make([]map[string]any, 0, len(tools))
	for _, tool := range tools {
		metadata := tool.Metadata()
		actions := make([]map[string]string, 0)
		
		for _, action := range tool.Actions() {
			actions = append(actions, map[string]string{
				"name":        action.Name(),
				"description": action.Description(),
			})
		}
		
		response = append(response, map[string]any{
			"name":        metadata.Name,
			"category":    metadata.Category,
			"subcategory": metadata.Subcategory,
			"description": metadata.Description,
			"actions":     actions,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (r *RESTAdapter) handleExecute(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Tool   string         `json:"tool"`
		Action string         `json:"action"`
		Input  map[string]any `json:"input"`
	}

	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	reg := registry.GetRegistry()
	tool, found := reg.GetTool(request.Tool)
	if !found {
		http.Error(w, fmt.Sprintf("Tool '%s' not found", request.Tool), http.StatusNotFound)
		return
	}

	var targetAction core.Action
	for _, action := range tool.Actions() {
		if action.Name() == request.Action {
			targetAction = action
			break
		}
	}

	if targetAction == nil {
		http.Error(w, fmt.Sprintf("Action '%s' not found", request.Action), http.StatusNotFound)
		return
	}

	deps := core.GetDependencyManager()
	opts := deps.GetDefaultOptions()
	
	result, err := r.Execute(targetAction, request.Input, opts...)
	if err != nil {
		http.Error(w, fmt.Sprintf("Action failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}