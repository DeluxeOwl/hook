
This is a small library for creating hook systems in Go. It lets you build components that can be extended with new behaviors without changing the original code.

The codebase is 66 lines of code.

When you trigger a hook, it calls a series of registered functions or handlers one by one. Each handler in the chain can inspect the event data, do some work, and then decide whether to pass control to the next handler or stop the process entirely. It's perfect for building plugin systems, data processing pipelines, or just making your code more modular.

### Usage

You can find the example below in [./example/main.go](./example/main.go).

We'll start with a `JobProcessor` struct that has a `hook.Hook` inside. It provides methods for other code to register handlers and to trigger the hook. This is the similar to thes tructs that you should define in your code.

```go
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
```

First, we'll create our processor.

```go
processor := &JobProcessor{}
```

Handlers can be simple functions, but they can also be structs. Using a struct is helpful when you need a handler to keep track of state. For example, this `CounterHandler` counts how many times it has been called.

```go
type CounterHandler struct {
	invocations int
}

func (c *CounterHandler) Handle(e *hook.Event[*Job]) error {
	c.invocations++
	fmt.Printf("[Struct Handler] This is invocation #%d for job %d.\n", c.invocations, e.Data.ID)
	return e.Next()
}
```

Then we create an instance of it.

```go
counter := &CounterHandler{}
```

Registering handlers is straightforward. To add a simple function for stateless logic, just use `Add`. This handler logs some data and calls `e.Next()` to continue the chain.

```go
processor.OnJob().Add(func(e *hook.Event[*Job]) error {
	fmt.Printf("[Function Handler] Logging job %d with payload: '%s'\n", e.Data.ID, e.Data.Payload)
	return e.Next()
})
```

You can also use handlers to stop the chain. This one checks the job for certain keywords and returns an error if it finds one. Notice it does not call `e.Next()`, which halts execution.

```go
processor.OnJob().Add(func(e *hook.Event[*Job]) error {
	fmt.Printf("[Validation Handler] Checking job %d...\n", e.Data.ID)
	if strings.Contains(e.Data.Payload, "invalid") {
		return fmt.Errorf("job %d is invalid", e.Data.ID)
	}
	return e.Next()
})
```

To register your stateful struct handler, use `AddHandler`. Here we add the counter instance we made earlier.

```go
processor.OnJob().AddHandler(counter)
```

Now let's run some jobs. A valid job will pass through all our handlers, executing them in the order they were added.

```go
validJob := &Job{ID: 101, Payload: "Process this data."}
processor.ProcessJob(validJob)
```

An invalid job will be stopped by our validation handler. The `CounterHandler` that was registered after it will never be called for this event.

```go
invalidJob := &Job{ID: 102, Payload: "This is an invalid job."}
processor.ProcessJob(invalidJob)
```

Running another valid job shows that our `CounterHandler`'s state is preserved across different hook triggers. Its internal count will correctly go up.

```go
anotherValidJob := &Job{ID: 103, Payload: "Another valid task."}
processor.ProcessJob(anotherValidJob)
```

Lastly, we can check the final count on our struct handler. The state was correctly maintained across all the hook triggers.

```go
fmt.Printf("\n--- Final State ---\n")
fmt.Printf("The CounterHandler was invoked %d times in total.\n", counter.invocations)
```