package internal

import (
	"context"
	"nft-marketplace/config"
	"nft-marketplace/internal/services"
	"nft-marketplace/pkg/logger"
)

// Scheduler Batch
func StartCronScheduler(cfg *config.Config, s *services.BatchService) {
	logger.Info("Jobs: Initializing cron scheduler")
	defer logger.Info("Jobs: Cron scheduler finished")
	ctx := context.Background()
	s.RunBatchJob(ctx)
}
