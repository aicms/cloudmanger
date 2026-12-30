package model

import "time"

// cst 中国标准时间（UTC+8）：到期判定以北京日历日为"今天"，
// 不受部署机时区影响（UTC 截断会把北京 0-8 点判错一天）。
var cst = time.FixedZone("CST", 8*3600)

// nowFunc 便于测试注入当前时间
var nowFunc = func() time.Time { return time.Now() }

// todayCST 返回北京日历日今天的零点时间（定位在 CST）
func todayCST() time.Time {
	y, m, d := nowFunc().In(cst).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, cst)
}

// TodayCST 返回北京日历日的今天（YYYY-MM-DD），所有到期查询/展示统一使用该口径
func TodayCST() string { return todayCST().Format("2006-01-02") }

// CSTDateAfter 返回北京日历日今天起 offset 天后的日期（YYYY-MM-DD）
func CSTDateAfter(offset int) string { return todayCST().AddDate(0, 0, offset).Format("2006-01-02") }

// ExpiryDaysLeft 返回距到期日的天数（北京日历日口径）：今天到期为 0，已过期为负数。
// expiry_date 可能是 YYYY-MM-DD 或带时间后缀（如 RFC3339 / "YYYY-MM-DD HH:mm:ss"），
// 统一截取前 10 位解析；空串 / 解析失败返回 (0, false)。
func ExpiryDaysLeft(s string) (int, bool) {
	if len(s) < 10 {
		return 0, false
	}
	t, err := time.Parse("2006-01-02", s[:10])
	if err != nil {
		return 0, false
	}
	today, _ := time.Parse("2006-01-02", TodayCST())
	return int(t.Sub(today).Hours() / 24), true
}

// ExpiryDateExpired 判断到期日是否已过期（早于今天的北京日历日）。
// 空串 / 解析失败视为未到期（不可删除）。
func ExpiryDateExpired(s string) bool {
	days, ok := ExpiryDaysLeft(s)
	return ok && days < 0
}
