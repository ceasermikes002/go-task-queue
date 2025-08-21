package main

import (
	"net/http"
	"time"

	"github.com/ceasermikes002/go-task-queue/internal/models"
	"github.com/ceasermikes002/go-task-queue/internal/queue"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)


var (
   q = queue.NewRedisQueue("localhost:6379")
   jobsEnqueued = prometheus.NewCounter(
	   prometheus.CounterOpts{
		   Name: "jobs_enqueued_total",
		   Help: "Total number of jobs enqueued.",
	   },
   )
)

func init() {
   prometheus.MustRegister(jobsEnqueued)
}

func main() {
		r := gin.Default()

		r.POST("/enqueue", func(c *gin.Context) {
		var req struct {
			Type    string `json:"type"`
			Payload string `json:"payload"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		jobID := uuid.New().String()
		job := models.Job{
			ID:         jobID,
			Queue:      "jobs",
			Payload:    req.Payload,
			Status:     models.StatusPending,
			RetryCount: 0,
			CreatedAt:  time.Now(),
		}
		jobJSON, err := job.ToJSON()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to serialize job"})
			return
		}
		   if _, err := q.Enqueue("jobs", jobJSON); err != nil {
			   c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			   return
		   }
		   jobsEnqueued.Inc()
		   c.JSON(http.StatusOK, gin.H{"jobID": jobID, "status": "queued"})
	})
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.Run(":8080")
}
