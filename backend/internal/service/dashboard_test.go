package service

import (
	"testing"

	"cloudmanager/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newDashboardTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Domain{}, &model.Server{}, &model.OperationLog{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	return db
}

// TestDashboardExpiryReminders 到期提醒统一包含域名与服务器（含已过期），按剩余天数升序
func TestDashboardExpiryReminders(t *testing.T) {
	db := newDashboardTestDB(t)
	rows := []interface{}{
		&model.Domain{DomainName: "expired.com", ExpiryDate: "2000-01-01", Status: "ok", Provider: "aliyun"},
		&model.Domain{DomainName: "soon.com", ExpiryDate: model.CSTDateAfter(5), Status: "ok", Provider: "tencent"},
		&model.Server{InstanceID: "i-expired", Name: "old-srv", ExpiryDate: "2000-01-01", Status: "Stopped", Provider: "aliyun"},
		&model.Server{InstanceID: "i-soon", Name: "soon-srv", CustomName: "自定义名", ExpiryDate: model.CSTDateAfter(2), Status: "Running", Provider: "tencent"},
		&model.Server{InstanceID: "i-far", Name: "far-srv", ExpiryDate: model.CSTDateAfter(400), Status: "Running", Provider: "aliyun"},
		&model.Server{InstanceID: "i-none", Name: "no-expiry-srv", ExpiryDate: "", Status: "Running", Provider: "aliyun"},
	}
	for _, r := range rows {
		if err := db.Create(r).Error; err != nil {
			t.Fatalf("种子数据失败: %v", err)
		}
	}

	o, err := NewDashboardService(db).Overview()
	if err != nil {
		t.Fatalf("Overview 失败: %v", err)
	}
	if o.DomainExpired != 1 || o.DomainExpiring != 1 {
		t.Errorf("域名到期统计错误: expired=%d expiring=%d", o.DomainExpired, o.DomainExpiring)
	}
	if o.ServerExpired != 1 || o.ServerExpiring != 1 {
		t.Errorf("服务器到期统计错误: expired=%d expiring=%d", o.ServerExpired, o.ServerExpiring)
	}
	if len(o.ExpiryReminders) != 4 {
		t.Fatalf("到期提醒应包含 4 条（2 已过期 + 2 即将到期），实际 %d 条: %+v", len(o.ExpiryReminders), o.ExpiryReminders)
	}
	// 已过期在前，且按剩余天数升序
	if o.ExpiryReminders[0].DaysLeft >= 0 || o.ExpiryReminders[1].DaysLeft >= 0 {
		t.Errorf("已过期资源应排在最前: %+v", o.ExpiryReminders[:2])
	}
	if o.ExpiryReminders[2].Name != "自定义名" || o.ExpiryReminders[2].DaysLeft != 2 {
		t.Errorf("服务器应展示自定义名称且按天数排序: %+v", o.ExpiryReminders[2])
	}
	if o.ExpiryReminders[3].Name != "soon.com" || o.ExpiryReminders[3].DaysLeft != 5 {
		t.Errorf("末位应为 5 天后到期域名: %+v", o.ExpiryReminders[3])
	}
}
