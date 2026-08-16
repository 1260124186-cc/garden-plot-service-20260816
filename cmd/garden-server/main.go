package main

import (
	"log"
	"net/http"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/service"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/transport"
)

func main() {
	repository := store.NewMemoryRepository()
	bookings := service.NewBookingService(repository)
	reports := service.NewReportService(repository)

	server := &http.Server{
		Addr:    ":8080",
		Handler: transport.NewHandler(bookings, reports),
	}
	log.Printf("garden plot service listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
