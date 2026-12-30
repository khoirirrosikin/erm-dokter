package di

import (
	"erm-dokter/internal/berkasdigital"
	"erm-dokter/internal/config"
	"erm-dokter/internal/pkg/logger"
)

func provideBerkasDigital(svc berkasdigital.Service, cfg *config.Config, log *logger.Logger) *berkasdigital.Handler {
	return berkasdigital.NewHandler(svc, cfg.EncryptionKey, log)
}
