package repo

import (
	"SolanaListener/config"
	"SolanaListener/internal/model"
	"SolanaListener/log"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type SolanaRepository struct {
	DB     *gorm.DB
	logger *log.LoggerZap
}

func NewSolanaRepository(dsn string) (*SolanaRepository, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&model.BaseNotification{}, &model.AccountChange{},
		&model.ProgramLog{}, &model.SignatureStatus{}, &model.SlotNotification{}); err != nil {
		// use zap logger directly for consistency
		zap.L().Error("AutoMigrate", zap.Error(err))
		return nil, err
	}

	repository := &SolanaRepository{
		DB:     db,
		logger: log.NewLogger(),
	}

	return repository, nil
}

func NewSolanaRepositoryWithConfig(cfg *config.Config) (*SolanaRepository, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseDNS), &gorm.Config{})
	if err != nil {
		zap.L().Error("Connect Data Error")
		return nil, err
	}
	if err := db.AutoMigrate(&model.BaseNotification{}, &model.AccountChange{},
		&model.ProgramLog{}, &model.SignatureStatus{}, &model.SlotNotification{}); err != nil {
		zap.L().Error("AutoMigrate", zap.Error(err))
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)
	// SetConnMaxIdleTime is available in go1.15+ (if unavailable you can omit)
	sqlDB.SetConnMaxIdleTime(cfg.DBConnMaxIdleTime)

	zap.L().Info("Configured DB connection pool",
		zap.Int("max_open_conns", cfg.DBMaxOpenConns),
		zap.Int("max_idle_conns", cfg.DBMaxIdleConns),
		zap.Duration("conn_max_lifetime", cfg.DBConnMaxLifetime),
		zap.Duration("conn_max_idle_time", cfg.DBConnMaxIdleTime),
	)

	repository := &SolanaRepository{
		DB:     db,
		logger: log.NewLogger(),
	}

	return repository, nil
}

func (r *SolanaRepository) SaveBaseNotification(n *model.BaseNotification) (uint, error) {
	if err := r.DB.Create(n).Error; err != nil {
		return 0, err
	}
	return n.ID, nil
}

func (r *SolanaRepository) SaveAccountChange(a *model.AccountChange) error {
	return r.DB.Create(a).Error
}

func (r *SolanaRepository) SaveProgramLog(pl *model.ProgramLog) error {
	return r.DB.Create(pl).Error
}

func (r *SolanaRepository) SaveSignatureStatus(ss *model.SignatureStatus) error {
	return r.DB.Create(ss).Error
}

func (r *SolanaRepository) SaveSlotNotification(sn *model.SlotNotification) error {
	return r.DB.Create(sn).Error
}

func (r *SolanaRepository) UpdateBaseNotification(id uint, updates map[string]interface{}) error {
	return r.DB.Model(&model.BaseNotification{}).Where("id = ?", id).Updates(updates).Error
}

// FindBaseNotificationByID finds base notification by ID
func (r *SolanaRepository) FindBaseNotificationByID(id uint) (*model.BaseNotification, error) {
	var notification model.BaseNotification
	err := r.DB.First(&notification, id).Error
	if err != nil {
		return nil, err
	}
	return &notification, nil
}
