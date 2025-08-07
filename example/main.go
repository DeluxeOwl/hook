package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/DeluxeOwl/hook"
)

type Job struct {
	ID      int
	Payload string
}

type CounterHandler struct {
	invocations int
}

func (c *CounterHandler) Handle(e *hook.Event[*Job]) error {
	c.invocations++
	fmt.Printf("[Struct Handler] This is invocation #%d for job %d.\n", c.invocations, e.Data.ID)
	return e.Next()
}

type JobProcessor struct {
	onJob hook.Hook[*Job]
}

func (p *JobProcessor) OnJob() hook.Register[*Job] {
	return &p.onJob
}

func (p *JobProcessor) ProcessJob(job *Job) {
	fmt.Printf("\n--- Processing Job %d ---\n", job.ID)
	if err := p.onJob.Trigger(job); err != nil {
		log.Printf("ERROR: Processing failed for job %d: %v", job.ID, err)
	} else {
		fmt.Printf("Successfully processed job %d.\n", job.ID)
	}
}

func main() {
	processor := &JobProcessor{}

	counter := &CounterHandler{}

	processor.OnJob().Add(func(e *hook.Event[*Job]) error {
		fmt.Printf("[Function Handler] Logging job %d with payload: '%s'\n", e.Data.ID, e.Data.Payload)
		return e.Next()
	})

	processor.OnJob().Add(func(e *hook.Event[*Job]) error {
		fmt.Printf("[Validation Handler] Checking job %d...\n", e.Data.ID)
		if strings.Contains(e.Data.Payload, "invalid") {
			return fmt.Errorf("job %d is invalid", e.Data.ID)
		}
		return e.Next()
	})

	processor.OnJob().AddHandler(counter)

	validJob := &Job{ID: 101, Payload: "Process this data."}
	processor.ProcessJob(validJob)

	invalidJob := &Job{ID: 102, Payload: "This is an invalid job."}
	processor.ProcessJob(invalidJob)

	anotherValidJob := &Job{ID: 103, Payload: "Another valid task."}
	processor.ProcessJob(anotherValidJob)

	fmt.Printf("\n--- Final State ---\n")
	fmt.Printf("The CounterHandler was invoked %d times in total.\n", counter.invocations)
}
