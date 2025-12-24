package repository

import (
	"context"

	"github.com/hik/data-veil/internal/model"
)

type PolicyRepository interface {
	Create(ctx context.Context, policy *model.MaskingPolicy) error
	GetByID(ctx context.Context, id uint64) (*model.MaskingPolicy, error)
	List(ctx context.Context, page, pageSize int) ([]model.MaskingPolicy, int64, error)
	Update(ctx context.Context, policy *model.MaskingPolicy) error
	Delete(ctx context.Context, id uint64) error
}

type policyRepo struct{}

func NewPolicyRepository() PolicyRepository {
	return &policyRepo{}
}

func (r *policyRepo) Create(ctx context.Context, policy *model.MaskingPolicy) error {
	return DB.WithContext(ctx).Create(policy).Error
}

func (r *policyRepo) GetByID(ctx context.Context, id uint64) (*model.MaskingPolicy, error) {
	var policy model.MaskingPolicy
	if err := DB.WithContext(ctx).First(&policy, id).Error; err != nil {
		return nil, err
	}
	return &policy, nil
}

func (r *policyRepo) List(ctx context.Context, page, pageSize int) ([]model.MaskingPolicy, int64, error) {
	var policies []model.MaskingPolicy
	var total int64

	db := DB.WithContext(ctx).Model(&model.MaskingPolicy{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Find(&policies).Error; err != nil {
		return nil, 0, err
	}

	return policies, total, nil
}

func (r *policyRepo) Update(ctx context.Context, policy *model.MaskingPolicy) error {
	return DB.WithContext(ctx).Save(policy).Error
}

func (r *policyRepo) Delete(ctx context.Context, id uint64) error {
	return DB.WithContext(ctx).Delete(&model.MaskingPolicy{}, id).Error
}
