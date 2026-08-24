package model

import (
	"strings"
	"time"
)

// Region 区域实体，支持层级树结构。
type Region struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	ParentID  string    `json:"parent_id"`
	Level     int       `json:"level"`
	CreatedAt time.Time `json:"created_at"`
}

// Validate 规范化并校验区域字段。
func (r *Region) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Code = strings.TrimSpace(r.Code)
	r.ParentID = strings.TrimSpace(r.ParentID)
	if r.Name == "" {
		return NewValidationError("name", "区域名称不能为空")
	}
	if r.Code == "" {
		return NewValidationError("code", "区域编码不能为空")
	}
	if r.Level < 0 {
		return NewValidationError("level", "区域层级不能为负数")
	}
	return nil
}

// RegionFilter 区域列表筛选条件。
type RegionFilter struct {
	ParentID string
	Level    int
	Keyword  string
}

// Match 判断区域是否命中筛选条件。
func (f RegionFilter) Match(r *Region) bool {
	if f.ParentID != "" && r.ParentID != f.ParentID {
		return false
	}
	if f.Level > 0 && r.Level != f.Level {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(r.Name), k) &&
			!strings.Contains(strings.ToLower(r.Code), k) {
			return false
		}
	}
	return true
}
