package api

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"

	"gov/internal/jobs"
	"gov/internal/storage"
	"gov/internal/webservice"
	"gov/pkg/models"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type API struct {
	Queue   *jobs.Queue
	Storage *storage.FileSystemStorage
}

func NewAPI(q *jobs.Queue, s *storage.FileSystemStorage) *API {
	return &API{Queue: q, Storage: s}
}

// existing Upload and Status methods unchanged...

func (api *API) WSHandler(w http.ResponseWriter, r *http.Request) {
	jobID := mux.Vars(r)["id"]
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "websocket upgrade failed", http.StatusBadRequest)
		return
	}

	// register
	webservice.DefaultHub.Subscribe(jobID, conn)

	// Optionally send current job state immediately
	if job, ok := api.Queue.Get(jobID); ok {
		conn.WriteJSON(map[string]interface{}{
			"job": job,
		})
	}

	// Keep connection open; read loop to detect client disconnects.
	go func() {
		defer func() {
			webservice.DefaultHub.Unsubscribe(jobID, conn)
			conn.Close()
		}()
		for {
			// We don't expect client messages; just read to detect close.
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	}()
}

func (api *API) Upload(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	defer file.Close()

	id := uuid.New().String()

	inputPath, err := api.Storage.SaveInput(file, header.Filename)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	job := &models.Job{
		ID:         id,
		InputPath:  inputPath,
		OutputPath: api.Storage.OutputPath(id),
		ThumbPath:  api.Storage.ThumbPath(id),
		Status:     models.StatusQueued,
	}

	api.Queue.Add(job)

	json.NewEncoder(w).Encode(job)
}

func (api *API) Status(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	job, ok := api.Queue.Get(id)
	if !ok {
		http.Error(w, "not found", 404)
		return
	}

	json.NewEncoder(w).Encode(job)
}
