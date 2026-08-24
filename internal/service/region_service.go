package service

import (
	"sort"
	"time"

	"geolocation/internal/model"
	"geolocation/pkg/idgen"
)

// RegionNode 区域树节点。
type RegionNode struct {
	Region   *model.Region `json:"region"`
	Children []RegionNode  `json:"children"`
}

// CreateRegion 创建区域。
func (s *Service) CreateRegion(input model.Region) (*model.Region, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if input.ParentID != "" {
		if _, err := s.store.GetRegion(input.ParentID); err != nil {
			return nil, model.NewValidationError("parent_id", "父级区域不存在")
		}
	}
	r := &model.Region{
		ID:        idgen.Hex(),
		Name:      input.Name,
		Code:      input.Code,
		ParentID:  input.ParentID,
		Level:     input.Level,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateRegion(r); err != nil {
		return nil, err
	}
	return r, nil
}

// GetRegion 按 ID 获取区域。
func (s *Service) GetRegion(id string) (*model.Region, error) {
	return s.store.GetRegion(id)
}

// ListRegions 按筛选条件分页查询区域。
func (s *Service) ListRegions(filter model.RegionFilter, page, size int) ([]*model.Region, int, error) {
	all := s.store.ListRegions()
	matched := make([]*model.Region, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].Level != matched[j].Level {
			return matched[i].Level < matched[j].Level
		}
		return matched[i].Code < matched[j].Code
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Region{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateRegion 更新区域可编辑字段。
func (s *Service) UpdateRegion(id string, input model.Region) (*model.Region, error) {
	existing, err := s.store.GetRegion(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Code = input.Code
	existing.Level = input.Level
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRegion(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteRegion 删除区域，存在子区域时拒绝。
func (s *Service) DeleteRegion(id string) error {
	if _, err := s.store.GetRegion(id); err != nil {
		return err
	}
	for _, r := range s.store.ListRegions() {
		if r.ParentID == id {
			return model.NewValidationError("region", "区域存在子区域，无法删除")
		}
	}
	return s.store.DeleteRegion(id)
}

// RegionTree 构建完整区域树。
func (s *Service) RegionTree() []RegionNode {
	regions := s.store.ListRegions()
	children := make(map[string][]*model.Region)
	roots := make([]*model.Region, 0)
	for _, r := range regions {
		if r.ParentID == "" {
			roots = append(roots, r)
			continue
		}
		children[r.ParentID] = append(children[r.ParentID], r)
	}
	var build func(*model.Region) RegionNode
	build = func(r *model.Region) RegionNode {
		node := RegionNode{Region: r, Children: []RegionNode{}}
		sub := children[r.ID]
		sort.Slice(sub, func(i, j int) bool { return sub[i].Code < sub[j].Code })
		for _, c := range sub {
			node.Children = append(node.Children, build(c))
		}
		return node
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].Code < roots[j].Code })
	tree := make([]RegionNode, 0, len(roots))
	for _, r := range roots {
		tree = append(tree, build(r))
	}
	return tree
}

// Descendants 返回某区域的全部后代区域。
func (s *Service) Descendants(id string) []*model.Region {
	result := make([]*model.Region, 0)
	for _, r := range s.store.ListRegions() {
		if r.ParentID == id {
			result = append(result, r)
			result = append(result, s.Descendants(r.ID)...)
		}
	}
	return result
}
