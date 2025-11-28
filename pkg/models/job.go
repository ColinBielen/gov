package models

type JobStatus string

const (
	StatusQueued   JobStatus = "queued"
	StatusRunning  JobStatus = "running"
	StatusFailed   JobStatus = "failed"
	StatusFinished JobStatus = "finished"
)

type Job struct {
	ID         string    `json:"id"`
	InputPath  string    `json:"input_path"`
	OutputPath string    `json:"output_path"`
	ThumbPath  string    `json:"thumb_path"`
	Status     JobStatus `json:"status"`
	Error      string    `json:"error,omitempty"`
}
