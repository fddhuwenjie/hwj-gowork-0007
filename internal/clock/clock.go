package clock

import "time"

// Clock 可注入时钟接口
type Clock interface {
	Now() time.Time
}

// RealClock 真实时钟
type RealClock struct{}

func (RealClock) Now() time.Time {
	return time.Now()
}
