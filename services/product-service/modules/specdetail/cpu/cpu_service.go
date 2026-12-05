package cpu

import "log/slog"

type CPUService struct {
	repo   *CPURepository
	logger *slog.Logger
}

func NewCPUService(repo *CPURepository, log *slog.Logger) *CPUService {
	return &CPUService{repo: repo, logger: log}
}
