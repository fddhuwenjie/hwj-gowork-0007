package domain

import "errors"

var (
	ErrNotFound           = errors.New("记录不存在")
	ErrBatteryScrapped    = errors.New("电池已报废")
	ErrBatteryInUse       = errors.New("电池正在使用中")
	ErrBatteryNotAvailable = errors.New("电池不可用")
	ErrInvalidTime        = errors.New("无效的时间")
	ErrAlreadyRemoved     = errors.New("电池已拆下")
	ErrBeaconNotFound     = errors.New("航标不存在")
)
