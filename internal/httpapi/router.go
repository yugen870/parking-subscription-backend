package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/yugen870/parking-subscription-backend/internal/parking"
)

type Router struct {
	parkingService parking.Service
}

func NewRouter() http.Handler {
	router := Router{parkingService: parking.Service{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", router.health)
	mux.HandleFunc("POST /api/v1/parking/fee-preview", router.previewFee)
	return mux
}

func (router Router) health(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]string{
		"status":  "ok",
		"project": "parking-subscription-backend",
	})
}

func (router Router) previewFee(writer http.ResponseWriter, request *http.Request) {
	var payload parking.FeePreviewRequest
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	preview := router.parkingService.PreviewFee(payload)
	writeJSON(writer, http.StatusOK, preview)
}

func writeJSON(writer http.ResponseWriter, status int, payload any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(payload)
}
