package repository

import (
	"cloudmanager/internal/model"

	"gorm.io/gorm"
)

type DomainRepository struct{ db *gorm.DB }

func NewDomainRepository(db *gorm.DB) *DomainRepository { return &DomainRepository{db: db} }

func (r *DomainRepository) Paginate(q model.DomainQuery) (*model.PageResult, error) {
	var list []model.Domain
	var total int64
	tx := r.db.Model(&model.Domain{})
	if q.Provider != "" {
		tx = tx.Where("provider = ?", q.Provider)
	}
	if q.Status != "" {
		today := model.TodayCST()
		future := model.CSTDateAfter(model.ExpiryRemindDays)
		switch q.Status {
		case "expired":
			tx = tx.Where("length(expiry_date) >= 10 AND substr(expiry_date, 1, 10) < ?", today)
		case "expiring":
			tx = tx.Where("length(expiry_date) >= 10 AND substr(expiry_date, 1, 10) >= ? AND substr(expiry_date, 1, 10) <= ?", today, future)
		case "ok":
			tx = tx.Where("expiry_date IS NULL OR expiry_date = '' OR length(expiry_date) < 10 OR substr(expiry_date, 1, 10) > ?", future)
		default:
			tx = tx.Where("status = ?", q.Status)
		}
	}
	if q.Keyword != "" {
		like := "%" + q.Keyword + "%"
		tx = tx.Where("domain_name LIKE ?", like)
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}
	if err := tx.Order("(expiry_date IS NULL OR expiry_date = '') ASC, substr(expiry_date, 1, 10) ASC, id DESC").Offset(q.Offset()).Limit(q.PageSize).Find(&list).Error; err != nil {
		return nil, err
	}
	return &model.PageResult{List: list, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

func (r *DomainRepository) FindByID(id uint) (*model.Domain, error) {
	var d model.Domain
	if err := r.db.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DomainRepository) FindByName(name string) (*model.Domain, error) {
	var d model.Domain
	if err := r.db.Where("domain_name = ?", name).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DomainRepository) Upsert(d *model.Domain) error {
	var exist model.Domain
	err := r.db.Where("cloud_account_id = ? AND domain_name = ?", d.CloudAccountID, d.DomainName).First(&exist).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(d).Error
	}
	if err != nil {
		return err
	}
	d.ID = exist.ID
	return r.db.Save(d).Error
}

// ListExpiringSoon 返回未来 days 天内到期的域名（不含已过期；按北京日历日）
func (r *DomainRepository) ListExpiringSoon(days int) ([]model.Domain, error) {
	var list []model.Domain
	today := model.TodayCST()
	future := model.CSTDateAfter(days)
	err := r.db.Where("length(expiry_date) >= 10 AND substr(expiry_date, 1, 10) >= ? AND substr(expiry_date, 1, 10) <= ?", today, future).
		Order("substr(expiry_date, 1, 10) ASC").Find(&list).Error
	return list, err
}
