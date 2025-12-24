package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hik/data-veil/internal/model"
	"github.com/hik/data-veil/internal/repository"
	"github.com/hik/data-veil/pkg/core"
)

type PolicyService interface {
	CreatePolicy(ctx context.Context, policy *model.MaskingPolicy) error
	GetPolicy(ctx context.Context, id uint64) (*model.MaskingPolicy, error)
	ListPolicies(ctx context.Context, page, pageSize int) ([]model.MaskingPolicy, int64, error)
	UpdatePolicy(ctx context.Context, id uint64, updates map[string]interface{}) error
	DeletePolicy(ctx context.Context, id uint64) error
}

type policyService struct {
	repo repository.PolicyRepository
}

func NewPolicyService(repo repository.PolicyRepository) PolicyService {
	return &policyService{repo: repo}
}

func (s *policyService) CreatePolicy(ctx context.Context, policy *model.MaskingPolicy) error {
	// 1. 校验 AlgoType
	switch core.MaskingType(policy.AlgoType) {
	case core.MaskReplace, core.MaskHash, core.MaskFPE:
		// valid
	default:
		return fmt.Errorf("invalid algo_type: %s", policy.AlgoType)
	}

	// 2. 校验 AlgoParams JSON 格式
	if len(policy.AlgoParams) > 0 {
		var params map[string]interface{}
		if err := json.Unmarshal(policy.AlgoParams, &params); err != nil {
			return fmt.Errorf("invalid algo_params json: %v", err)
		}
	}

	// 3. 校验 MatchExpression (正则预编译检查)
	// 这里可以引入 detector 包进行检查，为了解耦暂时跳过，或者在 Phase 4 集成

	return s.repo.Create(ctx, policy)
}

func (s *policyService) GetPolicy(ctx context.Context, id uint64) (*model.MaskingPolicy, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *policyService) ListPolicies(ctx context.Context, page, pageSize int) ([]model.MaskingPolicy, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	return s.repo.List(ctx, page, pageSize)
}

func (s *policyService) UpdatePolicy(ctx context.Context, id uint64, updates map[string]interface{}) error {
	// 简单实现：先查后改
	policy, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 这里可以添加更多字段校验

	// 使用 Map 更新，避免 GORM 零值问题
	// 注意：这里需要 repo 支持 Map 更新，或者手动赋值
	// 为了简化，这里暂时手动赋值（仅示例部分字段）
	if name, ok := updates["name"].(string); ok {
		policy.Name = name
	}
	// ... 其他字段赋值逻辑 ...

	return s.repo.Update(ctx, policy)
}

func (s *policyService) DeletePolicy(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}
