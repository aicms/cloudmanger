package model

import (
	"testing"
	"time"
)

func TestExpiryDateExpired(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"", false},                     // 无到期日（按量付费）不可删
		{"garbage", false},              // 过短，守卫直接返回未到期
		{"2000-01-0", false},            // 9 位，守卫
		{"2020-13-45T00:00:00Z", false}, // ≥10 位但解析失败视为未到期
		{"2000-01-01", true},            // 纯日期已过期
		{"2000-01-01T16:00:00Z", true},  // RFC3339 带时间后缀，截前 10 位
		{"2999-12-31", false},           // 未来日期
	}
	for _, c := range cases {
		if got := ExpiryDateExpired(c.in); got != c.want {
			t.Errorf("ExpiryDateExpired(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestExpiryDateExpiredTimezoneBoundary 到期判定必须以北京日历日为"今天"。
// mock 时钟设在北京时间 2030-01-01 00:30（UTC 仍是 2029-12-31）：
// 若实现用 UTC 截断当"今天"（或忽略注入的时钟），2029-12-31 会被判为未到期。
func TestExpiryDateExpiredTimezoneBoundary(t *testing.T) {
	orig := nowFunc
	defer func() { nowFunc = orig }()
	cst := time.FixedZone("CST", 8*3600)
	nowFunc = func() time.Time { return time.Date(2030, 1, 1, 0, 30, 0, 0, cst) }

	if !ExpiryDateExpired("2029-12-31T18:00:00Z") {
		t.Error("北京时间 2030-01-01 00:30，昨天(本地)到期的 RFC3339 记录应判定为已过期")
	}
	if !ExpiryDateExpired("2029-12-31") {
		t.Error("北京时间 2030-01-01 00:30，昨天的日期应判定为已过期")
	}
	if ExpiryDateExpired("2030-01-01") {
		t.Error("北京日历日的今天不应判定为已过期")
	}
}

func TestExpiryDaysLeft(t *testing.T) {
	orig := nowFunc
	defer func() { nowFunc = orig }()
	cst := time.FixedZone("CST", 8*3600)
	nowFunc = func() time.Time { return time.Date(2030, 1, 15, 23, 0, 0, 0, cst) }

	cases := []struct {
		in     string
		want   int
		wantOK bool
	}{
		{"", 0, false},
		{"garbage", 0, false},
		{"2020-13-45T00:00:00Z", 0, false},
		{"2030-01-15", 0, true},
		{"2030-01-15 10:00:00", 0, true},
		{"2030-01-14", -1, true},
		{"2030-02-14", 30, true},
		{"2030-01-15T18:00:00Z", 0, true},
	}
	for _, c := range cases {
		got, ok := ExpiryDaysLeft(c.in)
		if ok != c.wantOK || got != c.want {
			t.Errorf("ExpiryDaysLeft(%q) = (%d,%v), want (%d,%v)", c.in, got, ok, c.want, c.wantOK)
		}
	}
}

// TestComputeDomainStatus 域名状态统一按北京日历日、支持带时间后缀的到期日
func TestComputeDomainStatus(t *testing.T) {
	orig := nowFunc
	defer func() { nowFunc = orig }()
	cst := time.FixedZone("CST", 8*3600)
	nowFunc = func() time.Time { return time.Date(2030, 1, 15, 0, 30, 0, 0, cst) }

	cases := []struct {
		in   string
		want string
	}{
		{"", "ok"},
		{"garbage", "ok"},
		{"2030-01-14T23:59:59+08:00", "expired"},
		{"2030-01-14 10:00:00", "expired"},
		{"2030-01-15", "expiring"}, // 今日到期算即将到期
		{"2030-02-14", "expiring"}, // 第 30 天仍在提醒阈值内
		{"2030-02-15", "ok"},       // 第 31 天正常
	}
	for _, c := range cases {
		if got := ComputeDomainStatus(c.in); got != c.want {
			t.Errorf("ComputeDomainStatus(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
