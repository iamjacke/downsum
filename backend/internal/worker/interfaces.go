package worker

// PoolInterface defines the interface for the worker pool
type PoolInterface interface {
	SubmitTask(task *Task) error
	Start()
	GracefulStop()
}
