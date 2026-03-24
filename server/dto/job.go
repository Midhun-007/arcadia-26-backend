package dto

import "errors"

// Job DTO
type JobDTO struct {
	Resolver 				Resolver				`json:"resolver"`
	Turns						uint						`json:"turns"`
}

// Dispatch A Job
func (job *JobDTO) DispatchJob(ctx *EventDTO) error {
	if job == nil {
		return errors.New("cannot dispatch missing job")
	}
	return job.Resolver(ctx)
}