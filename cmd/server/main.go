package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"gov/internal/api"
	"gov/internal/jobs"
	"gov/internal/processing"
	"gov/internal/storage"
)

func main() {
	if err := processing.IsAvailable(); err != nil {

		log.Fatalf("ffmpeg not installed: %v", err)
	}

	store := storage.NewFileSystemStorage("./data")
	queue := jobs.NewQueue()
	apiHandler := api.NewAPI(queue, store)

	jobs.StartWorker(queue)

	r := mux.NewRouter()
	r.HandleFunc("/upload", apiHandler.Upload).Methods("POST")
	r.HandleFunc("/status/{id}", apiHandler.Status).Methods("GET")

	log.Println("'Ello Gov!' Listening on port 8080")
	http.ListenAndServe(":8080", r)
}
