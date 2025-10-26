package handlers

import (
	"net/http"

	billingorchestrator "github.com/d4vz/golang-kafka/internal/billing-orchestrator"
	"github.com/d4vz/golang-kafka/pkg/web"
	"github.com/go-chi/chi/v5"
)

type Handlers struct {
	billingOrchestratorService billingorchestrator.Service
}

func NewHandlers(billingOrchestratorService billingorchestrator.Service) *Handlers {
	return &Handlers{billingOrchestratorService: billingOrchestratorService}
}

func (h Handlers) HealthCheck(w http.ResponseWriter, r *http.Request) {
	web.EncodeJSON(w, http.StatusOK, map[string]string{"message": "OK"})
}

func (h Handlers) ProcessSale(w http.ResponseWriter, r *http.Request) {
	inventoryID := chi.URLParam(r, "inventory_id")

	if inventoryID == "" {
		web.EncodeJSON(w, http.StatusBadRequest, map[string]string{"error": "inventory_id is required"})
		return
	}

	var request billingorchestrator.ProcessSaleRequest
	if err := web.DecodeJSON(r, &request); err != nil {
		web.EncodeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if err := h.billingOrchestratorService.ProcessSale(r.Context(), request); err != nil {
		web.EncodeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	web.EncodeJSON(w, http.StatusOK, map[string]string{"message": "sale processed successfully"})
}
