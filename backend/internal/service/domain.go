package service

import (
	"errors"

	"cloudmanager/internal/model"
	"cloudmanager/internal/repository"

	"gorm.io/gorm"
)

type DomainService struct{ db *gorm.DB }

func NewDomainService(db *gorm.DB) *DomainService { return &DomainService{db: db} }

func (s *DomainService) Paginate(q model.DomainQuery) (*model.PageResult, error) {
	q.Normalize()
	res, err := repository.NewDomainRepository(s.db).Paginate(q)
	if err != nil {
		return nil, err
	}
	// 按当前日期实时重算状态展示，避免依赖上次同步写入的旧 status
	if list, ok := res.List.([]model.Domain); ok {
		for i := range list {
			list[i].Status = model.ComputeDomainStatus(list[i].ExpiryDate)
		}
		res.List = list
	}
	return res, nil
}

func (s *DomainService) FindByID(id uint) (*model.Domain, error) {
	d, err := repository.NewDomainRepository(s.db).FindByID(id)
	if err == nil {
		d.Status = model.ComputeDomainStatus(d.ExpiryDate)
	}
	return d, err
}

func (s *DomainService) ListExpiringSoon(days int) ([]model.Domain, error) {
	return repository.NewDomainRepository(s.db).ListExpiringSoon(days)
}

// Delete 删除已到期域名的本地记录；仅到期日早于今天（且有到期日）的记录可删。
// 该域名下的解析记录缓存一并删除（不动云端，下次同步随域名一起恢复）：
// 否则解析记录悬空不可编辑，且同步后域名以新 ID 重建会导致解析重复。
func (s *DomainService) Delete(id uint) error {
	d, err := repository.NewDomainRepository(s.db).FindByID(id)
	if err != nil {
		return errors.New("域名不存在")
	}
	if d.ExpiryDate == "" {
		return errors.New("该域名无到期日，不可删除记录")
	}
	if !model.ExpiryDateExpired(d.ExpiryDate) {
		return errors.New("仅已到期的域名可删除记录")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("domain_id = ?", id).Delete(&model.DNSRecord{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Domain{}, id).Error
	})
}
