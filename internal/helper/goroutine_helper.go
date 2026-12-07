package helper

import (
	"context"
	"fmt"
	"log"
	"sync"
)

// RunAsync executes a task in a goroutine with panic recovery and structured error logging.
func RunAsync(ctx context.Context, taskName string, fn func(ctx context.Context) error) {
	file, line, caller := CapturePosition(2)
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				LogErrorToTerminal(&AppError{
					Category:   ErrCategoryRuntime,
					StatusCode: StatusInternalServerError,
					Message:    fmt.Sprintf("Panic in async task %q", taskName),
					Err:        fmt.Errorf("panic: %v", rec),
					File:       file,
					Line:       line,
					Function:   caller,
					Endpoint:   "GOROUTINE:" + taskName,
					Timestamp:  NowWIBTime(),
				})
			}
		}()

		if err := fn(ctx); err != nil {
			appErr := ClassifyError(err)
			appErr.Endpoint = "GOROUTINE:" + taskName
			LogErrorToTerminal(appErr)
		}
	}()
}

// Job represents a unit of work executed by WorkerPool.
type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

// WorkerPool runs jobs concurrently across a fixed number of goroutine workers.
type WorkerPool struct {
	workers int
	jobs    chan Job
	wg      sync.WaitGroup
}

// NewWorkerPool initializes a goroutine worker pool with the given worker count and queue size.
func NewWorkerPool(workers, queueSize int) *WorkerPool {
	if workers <= 0 {
		workers = 4
	}
	if queueSize <= 0 {
		queueSize = 64
	}
	return &WorkerPool{
		workers: workers,
		jobs:    make(chan Job, queueSize),
	}
}

// Start spawns worker goroutines until ctx is cancelled or Shutdown is called.
func (wp *WorkerPool) Start(ctx context.Context) {
	for i := 1; i <= wp.workers; i++ {
		wp.wg.Add(1)
		go func(workerID int) {
			defer wp.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-wp.jobs:
					if !ok {
						return
					}
					wp.executeJob(ctx, workerID, job)
				}
			}
		}(i)
	}
	log.Printf("[WORKER_POOL] %s | started %d goroutine workers", FormatWIB(NowWIB()), wp.workers)
}

func (wp *WorkerPool) executeJob(ctx context.Context, workerID int, job Job) {
	defer func() {
		if rec := recover(); rec != nil {
			file, line, fn := CapturePosition(2)
			LogErrorToTerminal(&AppError{
				Category:   ErrCategoryRuntime,
				StatusCode: StatusInternalServerError,
				Message:    fmt.Sprintf("Worker-%d panic on job %q", workerID, job.Name),
				Err:        fmt.Errorf("panic: %v", rec),
				File:       file,
				Line:       line,
				Function:   fn,
				Endpoint:   "WORKER:" + job.Name,
				Timestamp:  NowWIBTime(),
			})
		}
	}()

	if err := job.Run(ctx); err != nil {
		appErr := ClassifyError(err)
		appErr.Endpoint = fmt.Sprintf("WORKER-%d:%s", workerID, job.Name)
		LogErrorToTerminal(appErr)
	}
}

// Submit enqueues a job without blocking if the queue is full (returns false if dropped).
func (wp *WorkerPool) Submit(job Job) bool {
	select {
	case wp.jobs <- job:
		return true
	default:
		return false
	}
}

// Shutdown closes the job channel and waits for all worker goroutines to finish.
func (wp *WorkerPool) Shutdown() {
	close(wp.jobs)
	wp.wg.Wait()
}
