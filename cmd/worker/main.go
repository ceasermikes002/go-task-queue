package main

import (
	"fmt"
	"os"
	"time"

	"github.com/ceasermikes002/go-task-queue/internal/models"
	"github.com/ceasermikes002/go-task-queue/internal/queue"
)

var q = queue.NewRedisQueue("localhost:6379")

func main() {
	fmt.Println("Worker Started...")

	workerID := os.Getenv("WORKER_ID")
	if workerID == "" {
		workerID = fmt.Sprintf("worker-%d", time.Now().UnixNano())
	}
	maxRetries := 3
	for {
		jobData, err := q.Dequeue("jobs")
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		job, err := models.JobFromJSON(jobData)
		if err != nil {
			fmt.Printf("[%s] Failed to parse job: %v\n", workerID, err)
			continue
		}
		job.Status = models.StatusRunning
		job.StartedAt = time.Now()
		fmt.Printf("[%s] Processing job [%s] with payload [%s]\n", workerID, job.ID, job.Payload)

		// Simulate job processing
		time.Sleep(2 * time.Second)

		// Simulate random failure for demonstration
		failed := false // set to true to test retries
		if failed {
			job.Status = models.StatusFailed
			job.FailedAt = time.Now()
			job.RetryCount++
			fmt.Printf("[%s] Job [%s] failed (retry %d)\n", workerID, job.ID, job.RetryCount)
			if job.RetryCount <= maxRetries {
				jobJSON, _ := job.ToJSON()
				q.Enqueue("jobs", jobJSON)
			} else {
				fmt.Printf("[%s] Job [%s] reached max retries\n", workerID, job.ID)
			}
			continue
		}

		job.Status = models.StatusSuccess
		job.CompletedAt = time.Now()
		fmt.Printf("[%s] Job [%s] completed\n", workerID, job.ID)
	}
}
