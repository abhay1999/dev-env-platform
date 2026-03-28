package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/abhaychaurasiya/devctl-backend/internal/api"
	"github.com/abhaychaurasiya/devctl-backend/internal/k8s"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	k8sClient, err := k8s.NewClient()
	if err != nil {
		log.Fatalf("failed to initialize Kubernetes client: %v", err)
	}

	router := api.NewRouter(k8sClient)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("devctl backend listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
