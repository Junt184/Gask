package model

import (
	"encoding/json"
	"time"
)

// PolicyStatus 策略状态
type PolicyStatus int

const (
	PolicyStatusDraft      PolicyStatus = 0
	PolicyStatusActive     PolicyStatus = 1
	PolicyStatusDeprecated PolicyStatus = 2
)

// MaskingPolicy 脱敏策略模型
type MaskingPolicy struct {
	ID              uint64          `gorm:"primaryKey;autoIncrement" json:"id"`
	Name            string          `gorm:"size:100;not null" json:"name" binding:"required"`
	MatchType       int             `gorm:"not null" json:"match_type" binding:"required"` // 1:Regex, 2:Keyword
	MatchExpression string          `gorm:"type:text;not null" json:"match_expression" binding:"required"`
	AlgoType        string          `gorm:"size:50;not null" json:"algo_type" binding:"required"`
	AlgoParams      json.RawMessage `gorm:"type:json" json:"algo_params"`
	Status          PolicyStatus    `gorm:"default:0" json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func (MaskingPolicy) TableName() string {
	return "masking_policies"
}
