package service

import (
	"strings"
	"testing"

	"cloudmanager/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newDomainTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Domain{}, &model.DNSRecord{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	return db
}

// TestDomainDeleteCascadesDNSRecords 删除已到期域名必须级联删除其解析记录缓存，
// 否则同步后域名以新 ID 重建时解析记录会按 (domain_id, record_id) 重复成两份。
func TestDomainDeleteCascadesDNSRecords(t *testing.T) {
	db := newDomainTestDB(t)
	dom := model.Domain{DomainName: "example.com", ExpiryDate: "2000-01-01", Status: "ok"}
	if err := db.Create(&dom).Error; err != nil {
		t.Fatalf("种子域名失败: %v", err)
	}
	// 列表返回应实时重算状态，而非沿用库里过期的 ok
	svc := NewDomainService(db)
	res, err := svc.Paginate(model.DomainQuery{PageQuery: model.PageQuery{Page: 1, PageSize: 20}})
	if err != nil {
		t.Fatalf("域名分页失败: %v", err)
	}
	if list, ok := res.List.([]model.Domain); ok {
		if len(list) != 1 || list[0].Status != "expired" {
			t.Errorf("域名状态应按当前日期重算为 expired，实际: %+v", list)
		}
	} else {
		t.Errorf("返回列表类型异常: %T", res.List)
	}
	rec := model.DNSRecord{DomainID: dom.ID, DomainName: "example.com", RecordID: "rec-1", Type: "A", Host: "www", Value: "1.2.3.4"}
	if err := db.Create(&rec).Error; err != nil {
		t.Fatalf("种子解析失败: %v", err)
	}
	other := model.DNSRecord{DomainID: dom.ID + 100, DomainName: "other.com", RecordID: "rec-2", Type: "A", Host: "@", Value: "2.3.4.5"}
	if err := db.Create(&other).Error; err != nil {
		t.Fatalf("种子其他域名解析失败: %v", err)
	}

	if err := svc.Delete(dom.ID); err != nil {
		t.Fatalf("删除域名失败: %v", err)
	}

	var domains, records, others int64
	db.Model(&model.Domain{}).Count(&domains)
	db.Model(&model.DNSRecord{}).Where("domain_id = ?", dom.ID).Count(&records)
	db.Model(&model.DNSRecord{}).Where("id = ?", other.ID).Count(&others)
	if domains != 0 {
		t.Errorf("域名应被删除，实际剩 %d 条", domains)
	}
	if records != 0 {
		t.Errorf("该域名的解析缓存应级联删除，实际剩 %d 条", records)
	}
	if others != 1 {
		t.Error("其他域名的解析缓存不应被误删")
	}
}

// TestDomainDeleteRejectsNotExpired 未到期 / 无到期日 / 不存在的域名不可删，且数据不被破坏
func TestDomainDeleteRejectsNotExpired(t *testing.T) {
	db := newDomainTestDB(t)
	future := model.Domain{DomainName: "future.com", ExpiryDate: "2999-12-31", Status: "ok"}
	noExpiry := model.Domain{DomainName: "noexpiry.com", ExpiryDate: "", Status: "ok"}
	if err := db.Create(&future).Error; err != nil {
		t.Fatalf("种子域名失败: %v", err)
	}
	if err := db.Create(&noExpiry).Error; err != nil {
		t.Fatalf("种子域名失败: %v", err)
	}

	svc := NewDomainService(db)
	cases := []struct {
		id      uint
		wantMsg string
	}{
		{future.ID, "仅已到期"},
		{noExpiry.ID, "无到期日"},
		{99999, "域名不存在"},
	}
	for _, c := range cases {
		err := svc.Delete(c.id)
		if err == nil || !strings.Contains(err.Error(), c.wantMsg) {
			t.Errorf("Delete(%d) 应报 %q，实际: %v", c.id, c.wantMsg, err)
		}
	}

	var count int64
	db.Model(&model.Domain{}).Count(&count)
	if count != 2 {
		t.Errorf("拒绝删除后域名不应减少，实际剩 %d 条", count)
	}
}
