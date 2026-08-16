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

func TestInUseBatteryCannotBeScrapped(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	beacon := mustRegisterBeacon(t, svc)
	battery := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(2, 0, 0))
	if _, err := svc.InstallBattery(beacon.ID, battery.ID, now); err != nil {
		t.Fatalf("安装失败: %v", err)
	}

	if err := svc.ScrapBattery(battery.ID); err != domain.ErrBatteryInUse {
		t.Fatalf("在用电池报废应返回 ErrBatteryInUse, 实际 %v", err)
	}
	got, err := svc.repo.GetBattery(battery.ID)
	if err != nil {
		t.Fatalf("查询电池失败: %v", err)
	}
	if got.Status != domain.BatteryStatusInUse {
		t.Fatalf("报废被拒后电池状态 = %s, want %s", got.Status, domain.BatteryStatusInUse)
	}
}

// TestScrapInUseBatteryLeavesNoContradiction 复现并防止“在用电池被直接报废、
// 安装记录仍保持有效而电池状态却变成已报废”的矛盾状态。
//
// 复现路径：把电池安装到航标上（状态 in_use）后直接调用 ScrapBattery。在缺少
// 报废约束的旧实现下，ScrapBattery 会成功返回 nil，电池状态被改为 scrapped，
// 而对应的安装记录 RemovedAt 仍为空（仍被 ListActiveInstallations 视为活跃），
// 于是出现“电池已报废但安装记录仍有效”的矛盾。本用例作为回归保护，确保该矛盾
// 不再可达：在用电池报废应被拒绝，电池仍为 in_use、安装记录仍活跃且二者一致。
func TestScrapInUseBatteryLeavesNoContradiction(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	beacon := mustRegisterBeacon(t, svc)
	battery := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(2, 0, 0))
	rec, err := svc.InstallBattery(beacon.ID, battery.ID, now)
	if err != nil {
		t.Fatalf("安装失败: %v", err)
	}

	// 复现：对在用电池直接报废
	scrapErr := svc.ScrapBattery(battery.ID)

	got, _ := svc.repo.GetBattery(battery.ID)
	inst, _ := svc.repo.GetInstallation(rec.ID)

	// 报废约束：在用电池报废应被拒绝
	if scrapErr != domain.ErrBatteryInUse {
		t.Errorf("在用电池报废应返回 ErrBatteryInUse, 实际 %v", scrapErr)
	}
	// 电池状态不应变为已报废
	if got.Status == domain.BatteryStatusScrapped {
		t.Errorf("矛盾状态：在用电池被直接报废, 状态变为 scrapped")
	}
	// 核心矛盾：电池已报废 + 安装记录仍活跃（未拆下）
	if got.Status == domain.BatteryStatusScrapped && inst.RemovedAt == nil {
		t.Errorf("矛盾状态：电池已报废但安装记录 %s 仍保持有效（RemovedAt 为空）", inst.ID)
	}
	// 电池应仍为在用
	if got.Status != domain.BatteryStatusInUse {
		t.Errorf("电池状态应保持 in_use, 实际 %s", got.Status)
	}
	// 报废被拒不应顺带关闭安装记录
	if inst.RemovedAt != nil {
		t.Errorf("报废被拒不应关闭安装记录, RemovedAt=%v", inst.RemovedAt)
	}
	// 安装记录仍应作为活跃安装被列出
	active := svc.repo.ListActiveInstallations()
	found := false
	for _, r := range active {
		if r.ID == rec.ID {
			found = true
		}
	}
	if !found {
		t.Errorf("安装记录应仍在活跃安装列表中, 实际 %d 条", len(active))
	}
}

// TestScrapAvailableBattery 未使用（可用）电池报废仍按原规则工作：状态由 available
// 变为 scrapped。
func TestScrapAvailableBattery(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	battery := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(2, 0, 0))

	if err := svc.ScrapBattery(battery.ID); err != nil {
		t.Fatalf("未使用电池报废失败: %v", err)
	}
	got, _ := svc.repo.GetBattery(battery.ID)
	if got.Status != domain.BatteryStatusScrapped {
		t.Errorf("未使用电池报废后状态应为 scrapped, 实际 %s", got.Status)
	}
}

// TestScrapAlreadyScrappedBatteryIsIdempotent 重复报废仍按原规则工作：对已报废电池
// 再次报废应幂等返回 nil，且状态保持 scrapped。
func TestScrapAlreadyScrappedBatteryIsIdempotent(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc, _ := newTestService(t, now)
	battery := mustRegisterBattery(t, svc, now.AddDate(-1, 0, 0), now.AddDate(2, 0, 0))

	if err := svc.ScrapBattery(battery.ID); err != nil {
		t.Fatalf("首次报废失败: %v", err)
	}
	// 重复报废：幂等，不应报错
	if err := svc.ScrapBattery(battery.ID); err != nil {
		t.Fatalf("重复报废应幂等返回 nil, 实际 %v", err)
	}
	got, _ := svc.repo.GetBattery(battery.ID)
	if got.Status != domain.BatteryStatusScrapped {
		t.Errorf("重复报废后状态应保持 scrapped, 实际 %s", got.Status)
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
