package jobs

import (
	"log"

	"gov/internal/processing"
)

func StartWorker(q *Queue) {
	go func() {
		for id := range q.Order {
			job, ok := q.Get(id)
			if !ok {
				continue
			}

			job.Status = "running"
			q.Update(job)

			log.Printf("[worker] processing job %s", id)

			// Transcode
			if err := processing.Transcode(job.InputPath, job.OutputPath); err != nil {
				job.Status = "failed"
				job.Error = err.Error()
				q.Update(job)
				continue
			}

			// Thumbnail
			if err := processing.GetThumbnail(job.InputPath, job.ThumbPath); err != nil {
				job.Status = "failed"
				job.Error = err.Error()
				q.Update(job)
				continue
			}

			job.Status = "finished"
			q.Update(job)

			log.Printf("[worker] job %s complete", id)
		}
	}()
}
