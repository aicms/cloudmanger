package model

import "testing"

func TestExpiryDateExpired(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"", false},                    // 无到期日（按量付费）不可删
		{"garbage", false},             // 解析失败视为未到期
		{"2000-01-01", true},           // 纯日期已过期
		{"2000-01-01T16:00:00Z", true}, // RFC3339 带时间后缀，截前 10 位
		{"2999-12-31", false},          // 未来日期
	}
	for _, c := range cases {
		if got := ExpiryDateExpired(c.in); got != c.want {
			t.Errorf("ExpiryDateExpired(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
