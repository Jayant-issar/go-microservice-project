package main

import (
	"log"
	"net/http"
	pkgHttp "ride-sharing/services/trip-service/internal/infrastructure/http"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
)

func main() {
	inmemrepo := repository.NewInmemRepository()
	svc, err := service.NewTripService(inmemrepo)
	mux := http.NewServeMux()
	if err != nil {
		log.Printf("There was an problem with starting the new service %v", err)
	}
	httpHandler := pkgHttp.HttpHandler{
		Service: svc,
	}

	mux.HandleFunc("POST /preview", httpHandler.HandlePreview)

	server := &http.Server{
		Addr:    ":8083",
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Printf("trip server start err: %d", err)
	}

}
