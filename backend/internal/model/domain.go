package model

// Domain 域名（同步缓存）
type Domain struct {
	BaseModel
	CloudAccountID   uint   `gorm:"index" json:"cloud_account_id"`
	Provider         string `gorm:"size:32;index" json:"provider"`
	DomainName       string `gorm:"size:128;index" json:"domain_name"`
	Registrar        string `gorm:"size:64" json:"registrar"`
	RegistrationDate string `gorm:"size:32" json:"registration_date"`
	ExpiryDate       string `gorm:"size:32;index" json:"expiry_date"`
	DNSServers       string `gorm:"size:256" json:"dns_servers"`
	Status           string `gorm:"size:32" json:"status"` // ok / expired / expiring
	SyncedAt         string `gorm:"size:32" json:"synced_at"`
}

// ExpiryRemindDays 到期提醒阈值（天）：N 天内到期记为即将到期
const ExpiryRemindDays = 30

// DomainStatusExpiring 将到期阈值天数（历史命名，等同 ExpiryRemindDays）
const DomainStatusExpiring = ExpiryRemindDays

// ComputeDomainStatus 按到期日期实时计算域名状态
// expired: 已过期; expiring: ExpiryRemindDays 天内到期; ok: 正常
// 与 ExpiryDateExpired 同口径：截取前 10 位解析，以北京日历日为"今天"
func ComputeDomainStatus(expiryDate string) string {
	days, ok := ExpiryDaysLeft(expiryDate)
	if !ok {
		return "ok"
	}
	switch {
	case days < 0:
		return "expired"
	case days <= DomainStatusExpiring:
		return "expiring"
	default:
		return "ok"
	}
}

type DomainQuery struct {
	PageQuery
	Provider string `form:"provider"`
	Status   string `form:"status"`
}
