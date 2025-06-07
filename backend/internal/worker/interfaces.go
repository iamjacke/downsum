package worker

// PoolInterface определяет интерфейс для пула воркеров
type PoolInterface interface {
	SubmitTask(task *Task) error
	Start()
	GracefulStop()
}
