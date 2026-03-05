package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"forge/internal/models"
)

// chatHandler forwards chat requests to the hybrid service
func (h *Handler) chatHandler(w http.ResponseWriter, r *http.Request) {
	var req models.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	if req.Message == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "message is required"})
		return
	}

	// Forward to hybrid service
	hybridReq := struct {
		Message   string `json:"message"`
		Context   string `json:"context,omitempty"`
		ProjectID string `json:"project_id,omitempty"`
	}{
		Message:   req.Message,
		Context:   req.Context,
		ProjectID: req.ProjectID,
	}

	reqBody, err := json.Marshal(hybridReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to marshal request"})
		return
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post("http://10.10.10.103:9622/query", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]string{"error": "chat service unavailable"})
		return
	}
	defer resp.Body.Close()

	var hybridResp models.ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&hybridResp); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to decode response"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	json.NewEncoder(w).Encode(hybridResp)
}
