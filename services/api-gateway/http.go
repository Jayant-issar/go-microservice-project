package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {

	var requestBody previewTripRequest

	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Error in decoding the body", http.StatusBadRequest)
		return
	}
	//TODO: call the trip service
	log.Print("trip preview was called")
}
