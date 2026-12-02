package main

import (
	"highload-service/handlers"
	"highload-service/metrics"
	"highload-service/services"
	"highload-service/utils"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	r := mux.NewRouter()

	r.Use(metrics.MetricsMiddleware)
	r.Use(utils.RateLimitMiddleware)

	r.Handle("/metrics", promhttp.Handler()).Methods("GET")
	var integrationService *services.IntegrationService
	var err error
	for i := 0; i < 10; i++ {
		integrationService, err = services.NewIntegrationService()
		if err == nil {
			log.Println("Connected to S3")
			break
		}
		log.Println("Waiting for S3:", err)
		time.Sleep(2 * time.Second)
	}
	userService := services.NewUserService()
	if err != nil {
		log.Println("S3 is not up: ", err)
	}
	userHandler := handlers.NewUserHandler(userService, integrationService)
	userHandler.RegisterRoutes(r)
	integrationHandler := handlers.NewIntegrationHandler(integrationService)
	integrationHandler.RegisterRoutes(r)

	log.Println("Server is run on port :8080")

	log.Fatal(http.ListenAndServe(":8080", r))
}
