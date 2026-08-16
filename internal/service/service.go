package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"beaconbattery/internal/clock"
	"beaconbattery/internal/domain"
)

// Repository 存储接口
type Repository interface {
	SaveBeacon(domain.Beacon) error
	GetBeacon(string) (domain.Beacon, error)
	SaveBattery(domain.Battery) error
	GetBattery(string) (domain.Battery, error)
	UpdateBatteryStatus(string, domain.BatteryStatus) error
	SaveInstallation(domain.InstallationRecord) error
	GetInstallation(string) (domain.InstallationRecord, error)
	GetActiveInstallationByBeacon(string) (domain.InstallationRecord, error)
	ListActiveInstallations() []domain.InstallationRecord
	UpdateInstallationRemove(string, time.Time, string) error
}

// Service 业务服务
type Service struct {
	repo Repository
	clk  clock.Clock
	mu   sync.Mutex // 保证复合操作的原子性
}

func NewService(repo Repository, clk clock.Clock) *Service {
	return &Service{repo: repo, clk: clk}
}

func (s *Service) generateID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b))
}

// RegisterBeacon 登记航标
func (s *Service) RegisterBeacon(name, location string) (domain.Beacon, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := domain.Beacon{
		ID:        s.generateID("beacon"),
		Name:      name,
		Location:  location,
		CreatedAt: s.clk.Now(),
	}
	if err := s.repo.SaveBeacon(b); err != nil {
		return domain.Beacon{}, err
	}
	return b, nil
}

// RegisterBattery 登记电池批次
func (s *Service) RegisterBattery(batchNumber string, productionDate, expiryDate time.Time) (domain.Battery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if expiryDate.Before(productionDate) {
		return domain.Battery{}, domain.ErrInvalidTime
	}
	b := domain.Battery{
		ID:             s.generateID("battery"),
		BatchNumber:    batchNumber,
		ProductionDate: productionDate,
		ExpiryDate:     expiryDate,
		Status:         domain.BatteryStatusAvailable,
	}
	if err := s.repo.SaveBattery(b); err != nil {
		return domain.Battery{}, err
	}
	return b, nil
}

// ScrapBattery 报废电池
func (s *Service) ScrapBattery(batteryID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := s.repo.GetBattery(batteryID)
	if err != nil {
		return err
	}
	if b.Status == domain.BatteryStatusScrapped {
		return nil // 幂等
	}
	if b.Status == domain.BatteryStatusInUse {
		return domain.ErrBatteryInUse
	}
	return s.repo.UpdateBatteryStatus(batteryID, domain.BatteryStatusScrapped)
}

// InstallBattery 安装电池，自动结束旧安装记录
func (s *Service) InstallBattery(beaconID, batteryID string, installedAt time.Time) (domain.InstallationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 检查航标存在
	if _, err := s.repo.GetBeacon(beaconID); err != nil {
		return domain.InstallationRecord{}, err
	}

	// 检查电池存在且状态为可用
	battery, err := s.repo.GetBattery(batteryID)
	if err != nil {
		return domain.InstallationRecord{}, err
	}
	if battery.Status == domain.BatteryStatusScrapped {
		return domain.InstallationRecord{}, domain.ErrBatteryScrapped
	}
	if battery.Status == domain.BatteryStatusInUse {
		return domain.InstallationRecord{}, domain.ErrBatteryInUse
	}
	if battery.Status != domain.BatteryStatusAvailable {
		return domain.InstallationRecord{}, domain.ErrBatteryNotAvailable
	}

	// 结束旧安装记录
	if oldRec, err := s.repo.GetActiveInstallationByBeacon(beaconID); err == nil {
		oldBattery, err := s.repo.GetBattery(oldRec.BatteryID)
		if err == nil {
			// 旧电池状态改为可用（除非已报废）
			if oldBattery.Status != domain.BatteryStatusScrapped {
				_ = s.repo.UpdateBatteryStatus(oldRec.BatteryID, domain.BatteryStatusAvailable)
			}
		}
		_ = s.repo.UpdateInstallationRemove(oldRec.ID, installedAt, "被新电池替换")
	}

	// 创建新安装记录
	rec := domain.InstallationRecord{
		ID:          s.generateID("install"),
		BeaconID:    beaconID,
		BatteryID:   batteryID,
		InstalledAt: installedAt,
	}
	if err := s.repo.SaveInstallation(rec); err != nil {
		return domain.InstallationRecord{}, err
	}
	// 更新电池状态为在用
	if err := s.repo.UpdateBatteryStatus(batteryID, domain.BatteryStatusInUse); err != nil {
		// 回滚？内存场景简单处理，实际可考虑事务；此处返回错误并尝试删除记录
		_ = s.repo.UpdateBatteryStatus(batteryID, domain.BatteryStatusAvailable)
		return domain.InstallationRecord{}, err
	}
	return rec, nil
}

// RemoveBattery 拆下电池并记录原因
func (s *Service) RemoveBattery(installationID string, removedAt time.Time, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if reason == "" {
		reason = "手动拆下"
	}
	rec, err := s.repo.GetInstallation(installationID)
	if err != nil {
		return err
	}
	battery, err := s.repo.GetBattery(rec.BatteryID)
	if err != nil {
		return err
	}
	if battery.Status != domain.BatteryStatusScrapped {
		_ = s.repo.UpdateBatteryStatus(rec.BatteryID, domain.BatteryStatusAvailable)
	}
	if err := s.repo.UpdateInstallationRemove(installationID, removedAt, reason); err != nil {
		return err
	}
	rec, err = s.repo.GetInstallation(installationID)
	if err != nil {
		return err
	}
	// 拆下后电池状态改为可用（除非已报废）
	battery, err = s.repo.GetBattery(rec.BatteryID)
	if err != nil {
		return err
	}
	if battery.Status != domain.BatteryStatusScrapped {
		_ = s.repo.UpdateBatteryStatus(rec.BatteryID, domain.BatteryStatusAvailable)
	}
	return nil
}

// ExpiringBatteryInfo 即将到期电池信息
type ExpiringBatteryInfo struct {
	InstallationID string    `json:"installation_id"`
	BeaconID       string    `json:"beacon_id"`
	BeaconName     string    `json:"beacon_name"`
	BatteryID      string    `json:"battery_id"`
	BatchNumber    string    `json:"batch_number"`
	ExpiryDate     time.Time `json:"expiry_date"`
	DaysRemaining  int       `json:"days_remaining"`
}

// ListExpiringBatteries 查询即将到期的在用电池
func (s *Service) ListExpiringBatteries(days int) ([]ExpiringBatteryInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clk.Now()
	deadline := now.AddDate(0, 0, days)

	var result []ExpiringBatteryInfo
	for _, rec := range s.repo.ListActiveInstallations() {
		battery, err := s.repo.GetBattery(rec.BatteryID)
		if err != nil {
			continue
		}
		if battery.ExpiryDate.After(now) && !battery.ExpiryDate.After(deadline) {
			beacon, err := s.repo.GetBeacon(rec.BeaconID)
			if err != nil {
				continue
			}
			daysRemaining := int(battery.ExpiryDate.Sub(now).Hours() / 24)
			result = append(result, ExpiringBatteryInfo{
				InstallationID: rec.ID,
				BeaconID:       beacon.ID,
				BeaconName:     beacon.Name,
				BatteryID:      battery.ID,
				BatchNumber:    battery.BatchNumber,
				ExpiryDate:     battery.ExpiryDate,
				DaysRemaining:  daysRemaining,
			})
		}
	}
	return result, nil
}
