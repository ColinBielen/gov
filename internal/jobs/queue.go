package jobs

import (
	"sync"

	"gov/pkg/models"
)

type Queue struct {
	Jobs  map[string]*models.Job
	Order chan string
	mu    sync.RWMutex
}

func NewQueue() *Queue {
	return &Queue{
		Jobs:  make(map[string]*models.Job),
		Order: make(chan string, 100),
	}
}

func (q *Queue) Add(job *models.Job) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Jobs[job.ID] = job
	q.Order <- job.ID
}

func (q *Queue) Get(id string) (*models.Job, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	j, ok := q.Jobs[id]
	return j, ok
}

func (q *Queue) Update(job *models.Job) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Jobs[job.ID] = job
}
