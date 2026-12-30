package service

import (
	"strings"
	"testing"

	"cloudmanager/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// TestServerPaginateExpiryFilter 到期状态筛选：expired / expiring / none
func TestServerPaginateExpiryFilter(t *testing.T) {
	db := newServerTestDB(t)
	rows := []model.Server{
		{InstanceID: "i-old", Name: "old", ExpiryDate: "2000-01-01", Status: "Stopped"},
		{InstanceID: "i-soon", Name: "soon", ExpiryDate: model.CSTDateAfter(5), Status: "Running"},
		{InstanceID: "i-far", Name: "far", ExpiryDate: model.CSTDateAfter(365), Status: "Running"},
		{InstanceID: "i-none", Name: "none", ExpiryDate: "", Status: "Running"},
	}
	for i := range rows {
		if err := db.Create(&rows[i]).Error; err != nil {
			t.Fatalf("种子服务器失败: %v", err)
		}
	}
	svc := NewServerService(db, nil)
	cases := []struct {
		expiry string
		want   int
	}{
		{"expired", 1},
		{"expiring", 1},
		{"none", 1},
		{"", 4},
	}
	for _, c := range cases {
		res, err := svc.Paginate(model.ServerQuery{PageQuery: model.PageQuery{Page: 1, PageSize: 20}, Expiry: c.expiry})
		if err != nil {
			t.Fatalf("Paginate(expiry=%q) 失败: %v", c.expiry, err)
		}
		if res.Total != int64(c.want) {
			t.Errorf("expiry=%q 期望 %d 条，实际 %d 条", c.expiry, c.want, res.Total)
		}
	}
}

func newServerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Server{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	return db
}

// TestServerDeleteExpired 已到期服务器（含 RFC3339 带时间后缀）应允许删除本地记录
func TestServerDeleteExpired(t *testing.T) {
	db := newServerTestDB(t)
	cases := []model.Server{
		{InstanceID: "i-expired", ExpiryDate: "2000-01-01", Status: "Stopped"},
		{InstanceID: "i-expired-rfc3339", ExpiryDate: "2000-01-01T16:00:00Z", Status: "Stopped"},
	}
	for i := range cases {
		if err := db.Create(&cases[i]).Error; err != nil {
			t.Fatalf("种子服务器失败: %v", err)
		}
	}

	svc := NewServerService(db, nil)
	for _, c := range cases {
		if err := svc.Delete(c.ID); err != nil {
			t.Errorf("删除已到期服务器 %s 失败: %v", c.InstanceID, err)
		}
	}

	var count int64
	db.Model(&model.Server{}).Count(&count)
	if count != 0 {
		t.Errorf("到期服务器应被删除，实际剩 %d 条", count)
	}
}

// TestServerDeleteRejectsNotExpired 未到期 / 无到期日 / 不存在的服务器不可删，且数据不被破坏
func TestServerDeleteRejectsNotExpired(t *testing.T) {
	db := newServerTestDB(t)
	future := model.Server{InstanceID: "i-future", ExpiryDate: "2999-12-31", Status: "Running"}
	noExpiry := model.Server{InstanceID: "i-payg", ExpiryDate: "", Status: "Running"}
	if err := db.Create(&future).Error; err != nil {
		t.Fatalf("种子服务器失败: %v", err)
	}
	if err := db.Create(&noExpiry).Error; err != nil {
		t.Fatalf("种子服务器失败: %v", err)
	}

	svc := NewServerService(db, nil)
	errCases := []struct {
		id      uint
		wantMsg string
	}{
		{future.ID, "仅已到期"},
		{noExpiry.ID, "无到期日"},
		{99999, "服务器不存在"},
	}
	for _, c := range errCases {
		err := svc.Delete(c.id)
		if err == nil || !strings.Contains(err.Error(), c.wantMsg) {
			t.Errorf("Delete(%d) 应报 %q，实际: %v", c.id, c.wantMsg, err)
		}
	}

	var count int64
	db.Model(&model.Server{}).Count(&count)
	if count != 2 {
		t.Errorf("拒绝删除后服务器不应减少，实际剩 %d 条", count)
	}
}

// TestResolveServerExpiry 到期日解析：
// 云端提供时以云端为准；云端未提供时保留本地已有到期日（不得随同步推后，否则永不过期）；
// 仅新建且无到期日时生成未来日期。
func TestResolveServerExpiry(t *testing.T) {
	if got := resolveServerExpiry("i-1", "2026-11-15", "2020-01-01"); got != "2026-11-15" {
		t.Errorf("云端提供到期日时应采用云端值，实际 %q", got)
	}
	// 已过期记录云端不再返回到期字段：必须保留原过期日，否则会被改写成未来日期导致无法删除
	if got := resolveServerExpiry("i-1", "", "2026-11-15"); got != "2026-11-15" {
		t.Errorf("云端未提供时应保留本地已有到期日，实际 %q", got)
	}
	// 演示到期日：首次生成时在未来
	if got := resolveServerExpiry("i-1", "", ""); len(got) != 10 {
		t.Errorf("新建且无到期日时应生成 YYYY-MM-DD 格式日期，实际 %q", got)
	}
}
