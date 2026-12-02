package handlers

import (
	"encoding/json"
	"highload-service/services"
	"net/http"

	"github.com/gorilla/mux"
)

func (h *IntegrationHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/api/audit", h.GetAuditLogs).Methods("GET")
}

type IntegrationHandler struct {
	integrationService *services.IntegrationService
}

func NewIntegrationHandler(is *services.IntegrationService) *IntegrationHandler {
	return &IntegrationHandler{integrationService: is}
}

func (h *IntegrationHandler) GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	if h.integrationService == nil {
		http.Error(w, "S3 storage is not available", http.StatusServiceUnavailable)
		return
	}
	objects, err := h.integrationService.ListAuditObjects(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"count":   len(objects),
		"objects": objects,
	})
}
