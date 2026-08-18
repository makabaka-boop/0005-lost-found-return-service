package service

import (
	"context"
	"log"
	"time"
)

// SchedulerRunner 周期执行关闭超期物品的后台任务。
type SchedulerRunner struct {
	scheduler *SchedulerService
	interval  time.Duration
	overdue   time.Duration
}

// NewSchedulerRunner 组装后台任务运行器。
func NewSchedulerRunner(scheduler *SchedulerService, interval, overdue time.Duration) *SchedulerRunner {
	return &SchedulerRunner{scheduler: scheduler, interval: interval, overdue: overdue}
}

// Run 阻塞执行，直至 ctx 取消；每个周期关闭超期记录并记录日志。
func (r *SchedulerRunner) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			closed, err := r.scheduler.CloseOverdue(ctx, r.overdue, 500)
			if err != nil {
				log.Printf("scheduler close overdue: %v", err)
				continue
			}
			if closed > 0 {
				log.Printf("scheduler closed %d overdue items", closed)
			}
		}
	}
}
