package service

import (
	"sort"
	"strings"

	"cloudmanager/internal/model"
	"cloudmanager/internal/repository"

	"gorm.io/gorm"
)

type DashboardService struct{ db *gorm.DB }

func NewDashboardService(db *gorm.DB) *DashboardService { return &DashboardService{db: db} }

// ExpiryReminder 到期提醒条目：域名与服务器统一展示（含已过期与即将到期）
type ExpiryReminder struct {
	Kind       string `json:"kind"` // domain / server
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Provider   string `json:"provider"`
	ExpiryDate string `json:"expiry_date"`
	DaysLeft   int    `json:"days_left"` // 负数表示已过期天数
}

// Overview 仪表盘汇总数据
type Overview struct {
	ServerTotal     int64                `json:"server_total"`
	ServerRunning   int64                `json:"server_running"`
	ServerStopped   int64                `json:"server_stopped"`
	ServerExpiring  int64                `json:"server_expiring"`
	ServerExpired   int64                `json:"server_expired"`
	DomainTotal     int64                `json:"domain_total"`
	DomainExpiring  int64                `json:"domain_expiring"`
	DomainExpired   int64                `json:"domain_expired"`
	ProviderDist    map[string]int64     `json:"provider_dist"`
	StatusDist      map[string]int64     `json:"status_dist"`
	RegionDist      map[string]int64     `json:"region_dist"`
	ExpiryReminders []ExpiryReminder     `json:"expiry_reminders"`
	RecentLogs      []model.OperationLog `json:"recent_logs"`
}

func (s *DashboardService) Overview() (*Overview, error) {
	o := &Overview{
		ProviderDist:    map[string]int64{},
		StatusDist:      map[string]int64{},
		RegionDist:      map[string]int64{},
		ExpiryReminders: []ExpiryReminder{},
	}

	srvRepo := repository.NewServerRepository(s.db)
	logRepo := repository.NewOperationLogRepository(s.db)

	statusDist, _ := srvRepo.CountByStatus()
	for k, v := range statusDist {
		o.StatusDist[k] = v
		o.ServerTotal += v
		if k == "Running" {
			o.ServerRunning = v
		}
		if k == "Stopped" {
			o.ServerStopped = v
		}
	}

	provDist, _ := srvRepo.CountByProvider()
	for k, v := range provDist {
		o.ProviderDist[k] = v
	}

	regionDist, _ := srvRepo.CountByRegion()
	for k, v := range regionDist {
		o.RegionDist[k] = v
	}

	var domainTotal int64
	s.db.Model(&model.Domain{}).Count(&domainTotal)
	o.DomainTotal = domainTotal

	// 到期统计与提醒（统一按北京日历日；已过期 + ExpiryRemindDays 天内即将到期）
	today := model.TodayCST()
	future := model.CSTDateAfter(model.ExpiryRemindDays)

	var expiredDomains, expiredServers int64
	s.db.Model(&model.Domain{}).Where("length(expiry_date) >= 10 AND substr(expiry_date, 1, 10) < ?", today).Count(&expiredDomains)
	s.db.Model(&model.Server{}).Where("length(expiry_date) >= 10 AND substr(expiry_date, 1, 10) < ?", today).Count(&expiredServers)
	o.DomainExpired = expiredDomains
	o.ServerExpired = expiredServers

	reminders := make([]ExpiryReminder, 0)
	var domains []model.Domain
	s.db.Where("length(expiry_date) >= 10 AND substr(expiry_date, 1, 10) <= ?", future).Find(&domains)
	for _, d := range domains {
		days, ok := model.ExpiryDaysLeft(d.ExpiryDate)
		if !ok {
			continue
		}
		reminders = append(reminders, ExpiryReminder{
			Kind: "domain", ID: d.ID, Name: d.DomainName, Provider: d.Provider,
			ExpiryDate: d.ExpiryDate, DaysLeft: days,
		})
	}
	var servers []model.Server
	s.db.Where("length(expiry_date) >= 10 AND substr(expiry_date, 1, 10) <= ?", future).Find(&servers)
	for _, sv := range servers {
		days, ok := model.ExpiryDaysLeft(sv.ExpiryDate)
		if !ok {
			continue
		}
		name := strings.TrimSpace(sv.CustomName)
		if name == "" {
			name = sv.Name
		}
		reminders = append(reminders, ExpiryReminder{
			Kind: "server", ID: sv.ID, Name: name, Provider: sv.Provider,
			ExpiryDate: sv.ExpiryDate, DaysLeft: days,
		})
	}
	sort.SliceStable(reminders, func(i, j int) bool {
		if reminders[i].DaysLeft != reminders[j].DaysLeft {
			return reminders[i].DaysLeft < reminders[j].DaysLeft
		}
		if reminders[i].Kind != reminders[j].Kind {
			return reminders[i].Kind < reminders[j].Kind
		}
		return reminders[i].Name < reminders[j].Name
	})
	o.ExpiryReminders = reminders
	for _, r := range reminders {
		if r.DaysLeft < 0 {
			continue
		}
		if r.Kind == "domain" {
			o.DomainExpiring++
		} else {
			o.ServerExpiring++
		}
	}

	// 最近操作日志（10条）
	o.RecentLogs, _ = logRepo.ListRecent(10)

	return o, nil
}
