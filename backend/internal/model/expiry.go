package model

import "time"

// ExpiryDateExpired 判断到期日是否已过期（早于今天）。
// expiry_date 可能是 YYYY-MM-DD 或 RFC3339 带时间后缀，统一截取前 10 位解析；
// 空串 / 解析失败视为未到期（不可删除）。
func ExpiryDateExpired(s string) bool {
	if len(s) < 10 {
		return false
	}
	t, err := time.Parse("2006-01-02", s[:10])
	if err != nil {
		return false
	}
	return t.Before(time.Now().Truncate(24 * time.Hour))
}
