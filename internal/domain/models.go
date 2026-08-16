package domain

import "time"

// Beacon 航标
type Beacon struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Location  string    `json:"location"`
	CreatedAt time.Time `json:"created_at"`
}

// BatteryStatus 电池状态
type BatteryStatus string

const (
	BatteryStatusAvailable BatteryStatus = "available" // 可用
	BatteryStatusInUse     BatteryStatus = "in_use"    // 在用
	BatteryStatusScrapped  BatteryStatus = "scrapped"  // 已报废
)

// Battery 电池批次
type Battery struct {
	ID             string        `json:"id"`
	BatchNumber    string        `json:"batch_number"`
	ProductionDate time.Time     `json:"production_date"`
	ExpiryDate     time.Time     `json:"expiry_date"`
	Status         BatteryStatus `json:"status"`
}

// InstallationRecord 安装更换记录
type InstallationRecord struct {
	ID           string     `json:"id"`
	BeaconID     string     `json:"beacon_id"`
	BatteryID    string     `json:"battery_id"`
	InstalledAt  time.Time  `json:"installed_at"`
	RemovedAt    *time.Time `json:"removed_at,omitempty"`
	RemoveReason string     `json:"remove_reason,omitempty"`
}
