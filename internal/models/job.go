
package models

import (
	"time"
	"encoding/json"
)

type JobStatus string

const (
	StatusPending JobStatus = "pending"
	StatusRunning JobStatus = "running"
	StatusFailed  JobStatus = "failed"
	StatusSuccess JobStatus = "success"
)

type Job struct {
	ID          string
	Queue       string
	Payload     string
	Status      JobStatus
	RetryCount  int
	CreatedAt   time.Time
	StartedAt   time.Time
	CompletedAt time.Time
	FailedAt    time.Time
}


func (j *Job) ToJSON() (string, error) {
	b, err := json.Marshal(j)
	return string(b), err
}

func JobFromJSON(data string) (*Job, error) {
	var j Job
	err := json.Unmarshal([]byte(data), &j)
	return &j, err
}
