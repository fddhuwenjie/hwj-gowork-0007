package service

import (
	"testing"
	"time"

	"beaconbattery/internal/domain"
	"beaconbattery/internal/store"
)

type fakeClock struct {
	now time.Time
}

func (f fakeClock) Now() time.Time { return f.now }

func newTestService(t *testing.T, now time.Time) (*Service, *store.MemoryStore) {
	t.Helper()
	mem := store.NewMemoryStore()
	svc := NewService(mem, fakeClock{now: now})
	return svc, mem
}

func mustRegisterBeacon(t *testing.T, svc *Service) domain.Beacon {
	t.Helper()
	b, err := svc.RegisterBeacon("测试航标", "测试位置")
	if err != nil {
		t.Fatalf("登记航标失败: %v", err)
	}
	return b
}

func mustRegisterBattery(t *testing.T, svc *Service, prod, expiry time.Time) domain.Battery {
	t.Helper()
	b, err := svc.RegisterBattery("批次001", prod, expiry)
	if err != nil {
		t.Fatalf("登记电池失败: %v", err)
	}
	return b
}

func TestInstallBatteryReplacesOldAndUpdatesStatus(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	beacon := mustRegisterBeacon(t, svc)
	b1 := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(2, 0, 0))
	b2 := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(2, 0, 0))

	// 安装第一块电池
	rec1, err := svc.InstallBattery(beacon.ID, b1.ID, now)
	if err != nil {
		t.Fatalf("第一次安装失败: %v", err)
	}
	// 验证电池状态
	battery1, _ := svc.repo.GetBattery(b1.ID)
	if battery1.Status != domain.BatteryStatusInUse {
		t.Errorf("电池1状态应为 in_use, 实际 %s", battery1.Status)
	}

	// 安装第二块电池，自动结束旧记录
	installTime2 := now.Add(time.Hour)
	rec2, err := svc.InstallBattery(beacon.ID, b2.ID, installTime2)
	if err != nil {
		t.Fatalf("第二次安装失败: %v", err)
	}
	// 旧记录已结束
	oldRec, _ := svc.repo.GetInstallation(rec1.ID)
	if oldRec.RemovedAt == nil || !oldRec.RemovedAt.Equal(installTime2) {
		t.Errorf("旧记录应已结束，RemovedAt=%v", oldRec.RemovedAt)
	}
	// 旧电池状态变为可用
	battery1, _ = svc.repo.GetBattery(b1.ID)
	if battery1.Status != domain.BatteryStatusAvailable {
		t.Errorf("电池1状态应为 available, 实际 %s", battery1.Status)
	}
	// 新电池状态在用
	battery2, _ := svc.repo.GetBattery(b2.ID)
	if battery2.Status != domain.BatteryStatusInUse {
		t.Errorf("电池2状态应为 in_use, 实际 %s", battery2.Status)
	}
	// 新记录应处于活跃状态
	newRec, _ := svc.repo.GetInstallation(rec2.ID)
	if newRec.RemovedAt != nil {
		t.Errorf("新记录不应有 RemovedAt")
	}
}

func TestRemoveBatteryValidatesTime(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	beacon := mustRegisterBeacon(t, svc)
	battery := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(2, 0, 0))
	rec, err := svc.InstallBattery(beacon.ID, battery.ID, now)
	if err != nil {
		t.Fatalf("安装失败: %v", err)
	}

	// 拆下时间早于安装时间，应报错
	err = svc.RemoveBattery(rec.ID, now.Add(-time.Hour), "测试")
	if err != domain.ErrInvalidTime {
		t.Errorf("期望 ErrInvalidTime, 实际 %v", err)
	}

	// 正常拆下
	err = svc.RemoveBattery(rec.ID, now.Add(24*time.Hour), "正常拆下")
	if err != nil {
		t.Fatalf("正常拆下失败: %v", err)
	}
	// 再次拆下报错
	err = svc.RemoveBattery(rec.ID, now.Add(48*time.Hour), "再次拆下")
	if err != domain.ErrAlreadyRemoved {
		t.Errorf("期望 ErrAlreadyRemoved, 实际 %v", err)
	}
}

func TestScrappedBatteryCannotBeInstalled(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	beacon := mustRegisterBeacon(t, svc)
	battery := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(2, 0, 0))

	// 报废电池
	if err := svc.ScrapBattery(battery.ID); err != nil {
		t.Fatalf("报废失败: %v", err)
	}
	// 尝试安装报废电池
	_, err := svc.InstallBattery(beacon.ID, battery.ID, now)
	if err != domain.ErrBatteryScrapped {
		t.Errorf("期望 ErrBatteryScrapped, 实际 %v", err)
	}
}

func TestListExpiringBatteries(t *testing.T) {
	now := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	beacon1 := mustRegisterBeacon(t, svc)
	beacon2 := mustRegisterBeacon(t, svc)

	// 电池1：5天后到期（即将到期）
	b1 := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(0, 0, 5))
	// 电池2：30天后到期（不在7天窗口内）
	b2 := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(0, 0, 30))

	_, err := svc.InstallBattery(beacon1.ID, b1.ID, now)
	if err != nil {
		t.Fatalf("安装b1失败: %v", err)
	}
	_, err = svc.InstallBattery(beacon2.ID, b2.ID, now)
	if err != nil {
		t.Fatalf("安装b2失败: %v", err)
	}

	// 查询7天内到期
	list, err := svc.ListExpiringBatteries(7)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("期望1条结果, 实际 %d", len(list))
	}
	if list[0].BatteryID != b1.ID {
		t.Errorf("期望电池 %s, 实际 %s", b1.ID, list[0].BatteryID)
	}
	if list[0].DaysRemaining != 5 {
		t.Errorf("期望剩余5天, 实际 %d", list[0].DaysRemaining)
	}
}

func TestListExpiringBatteriesIncludesDeadline(t *testing.T) {
	now := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	beacon := mustRegisterBeacon(t, svc)
	battery := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(0, 0, 7))
	if _, err := svc.InstallBattery(beacon.ID, battery.ID, now); err != nil {
		t.Fatalf("安装电池失败: %v", err)
	}

	list, err := svc.ListExpiringBatteries(7)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(list) != 1 || list[0].BatteryID != battery.ID {
		t.Fatalf("恰好在窗口截止日到期的电池未返回: %+v", list)
	}
}

// TestListExpiringBatteriesWindowBoundaries 覆盖到期窗口的三类边界：
// 窗口内、窗口截止日当天、窗口外，确保截止日当天到期的电池被正确纳入。
func TestListExpiringBatteriesWindowBoundaries(t *testing.T) {
	now := time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)

	// 窗口内：3天后到期
	beaconIn := mustRegisterBeacon(t, svc)
	bIn := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(0, 0, 3))
	if _, err := svc.InstallBattery(beaconIn.ID, bIn.ID, now); err != nil {
		t.Fatalf("安装窗口内电池失败: %v", err)
	}

	// 窗口截止日：恰在7天后到期
	beaconDeadline := mustRegisterBeacon(t, svc)
	bDeadline := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(0, 0, 7))
	if _, err := svc.InstallBattery(beaconDeadline.ID, bDeadline.ID, now); err != nil {
		t.Fatalf("安装截止日电池失败: %v", err)
	}

	// 窗口外：8天后到期
	beaconOut := mustRegisterBeacon(t, svc)
	bOut := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(0, 0, 8))
	if _, err := svc.InstallBattery(beaconOut.ID, bOut.ID, now); err != nil {
		t.Fatalf("安装窗口外电池失败: %v", err)
	}

	list, err := svc.ListExpiringBatteries(7)
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("期望2条结果（窗口内+截止日），实际 %d: %+v", len(list), list)
	}

	got := make(map[string]bool, len(list))
	for _, info := range list {
		got[info.BatteryID] = true
	}
	if !got[bIn.ID] {
		t.Errorf("窗口内到期的电池未被返回")
	}
	if !got[bDeadline.ID] {
		t.Errorf("窗口截止日当天到期的电池未被返回")
	}
	if got[bOut.ID] {
		t.Errorf("窗口外到期的电池不应被返回")
	}
}
