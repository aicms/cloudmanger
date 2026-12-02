package model

import "time"

// cst 中国标准时间（UTC+8）：到期判定以北京日历日为"今天"，
// 不受部署机时区影响（UTC 截断会把北京 0-8 点判错一天）。
var cst = time.FixedZone("CST", 8*3600)

// nowFunc 便于测试注入当前时间
var nowFunc = func() time.Time { return time.Now() }

// ExpiryDateExpired 判断到期日是否已过期（早于今天的北京日历日）。
// expiry_date 可能是 YYYY-MM-DD 或 RFC3339 带时间后缀，统一截取前 10 位解析；
// 空串 / 解析失败视为未到期（不可删除）。
func ExpiryDateExpired(s string) bool {
	if len(s) < 10 {
		return false
	}
	day := s[:10]
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return false
	}
	return day < nowFunc().In(cst).Format("2006-01-02")
}
