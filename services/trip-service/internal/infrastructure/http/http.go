package http

import (
	"encoding/json"
	"log"
	"net/http"
	"ride-sharing/services/trip-service/internal/domain"
	pkgjson "ride-sharing/shared/json"
	"ride-sharing/shared/types"
)

type HttpHandler struct {
	Service domain.TripService
}

type previewTripRequest struct {
	UserID      string           `json:"userID"`
	Pickup      types.Coordinate `json:"pickup"`
	Destination types.Coordinate `json:"destination"`
}

func (h *HttpHandler) HandlePreview(w http.ResponseWriter, r *http.Request) {
	var reqBody previewTripRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		log.Print("there was an error in parsing the handle preview trip data")
		http.Error(w, "failed to parse JSON data", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	t, err := h.Service.GetRoute(ctx, &reqBody.Pickup, &reqBody.Destination)
	if err != nil {
		http.Error(w, "failed to get trip preview", http.StatusInternalServerError)
		return
	}

	pkgjson.WriteJson(w, http.StatusOK, t)
}
