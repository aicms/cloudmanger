package handler

import (
	"strconv"

	"cloudmanager/internal/model"

	"github.com/gin-gonic/gin"
)

// ListDomains 域名列表
func (h *H) ListDomains(c *gin.Context) {
	var q model.DomainQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		FailMsg(c, "参数错误")
		return
	}
	result, err := h.Svc.Domain.Paginate(q)
	if err != nil {
		FailMsg(c, err.Error())
		return
	}
	JSON(c, result)
}

// GetDomain 域名详情
func (h *H) GetDomain(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	d, err := h.Svc.Domain.FindByID(uint(id))
	if err != nil {
		FailMsg(c, "域名不存在")
		return
	}
	JSON(c, d)
}

// DeleteDomain 删除已到期域名的本地记录
func (h *H) DeleteDomain(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.Svc.Domain.Delete(uint(id)); err != nil {
		h.recordOp(c, "domain.delete", c.Param("id"), err.Error(), "failed")
		FailMsg(c, err.Error())
		return
	}
	h.recordOp(c, "domain.delete", c.Param("id"), "删除到期域名记录", "success")
	JSON(c, gin.H{"success": true})
}
