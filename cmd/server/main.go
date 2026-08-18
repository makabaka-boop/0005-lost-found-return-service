package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"lostfound/internal/config"
	"lostfound/internal/handler"
	"lostfound/internal/model"
	"lostfound/internal/repository"
	"lostfound/internal/server"
	"lostfound/internal/service"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	db, err := repository.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	// 组装仓储、服务与处理器。
	userRepo := repository.NewUserRepository(db.Pool())
	itemRepo := repository.NewItemRepository(db.Pool())
	claimRepo := repository.NewClaimRepository(db.Pool())
	logRepo := repository.NewStatusLogRepository(db.Pool())
	flagRepo := repository.NewFlagRepository(db.Pool())
	notifRepo := repository.NewNotificationRepository(db.Pool())
	matchingRepo := repository.NewMatchingRepository(db.Pool())
	statsRepo := repository.NewStatsRepository(db.Pool())
	historyRepo := repository.NewItemHistoryRepository(db.Pool())

	// 预置 system、管理员与普通用户，保证外键可解析。
	if _, err := userRepo.GetOrCreate(ctx, model.SystemOperatorID, model.RoleAdmin); err != nil {
		log.Fatalf("seed system: %v", err)
	}
	if _, err := userRepo.GetOrCreate(ctx, 1, model.RoleAdmin); err != nil {
		log.Fatalf("seed admin: %v", err)
	}
	if _, err := userRepo.GetOrCreate(ctx, 2, model.RoleUser); err != nil {
		log.Fatalf("seed user: %v", err)
	}

	validator := &service.Validator{}
	itemSvc := service.NewItemService(db, itemRepo, logRepo, notifRepo)
	claimSvc := service.NewClaimService(db, itemRepo, claimRepo, logRepo, notifRepo)
	flagSvc := service.NewFlagService(db, flagRepo, itemRepo, notifRepo)
	matchingSvc := service.NewMatchingService(matchingRepo, itemRepo)
	statsSvc := service.NewStatsService(statsRepo)
	notifSvc := service.NewNotificationService(notifRepo)
	schedulerSvc := service.NewSchedulerService(db, historyRepo, itemRepo, logRepo)

	healthH := handler.NewHealth()
	itemH := handler.NewItemHandler(itemSvc, validator)
	claimH := handler.NewClaimHandler(claimSvc)
	flagH := handler.NewFlagHandler(flagSvc)
	matchingH := handler.NewMatchingHandler(matchingSvc)
	statsH := handler.NewStatsHandler(statsSvc)
	notifH := handler.NewNotificationHandler(notifSvc)

	router := server.New(healthH, itemH, claimH, flagH, matchingH, statsH, notifH)

	// 后台任务：周期性自动关闭超期未处理记录。
	schedCtx, cancelSched := context.WithCancel(context.Background())
	defer cancelSched()
	runner := service.NewSchedulerRunner(schedulerSvc, cfg.SchedulerInterval, cfg.SchedulerOverdue)
	go runner.Run(schedCtx)

	srv := &http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	// 优雅退出：收到信号后关闭 HTTP 服务与后台任务。
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		cancelSched()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("listening on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
		os.Exit(1)
	}
}
