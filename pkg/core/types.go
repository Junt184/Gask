package core

import "context"

// MaskingType 定义脱敏算法类型
type MaskingType string

const (
	MaskReplace MaskingType = "replace"
	MaskHash    MaskingType = "hash"
	MaskFPE     MaskingType = "fpe"
)

// MaskingStrategy 定义脱敏算法策略接口
type MaskingStrategy interface {
	// Mask 执行脱敏
	// input: 原始字符串
	// params: 算法参数 (例如 start, end, symbol)
	// 返回: 脱敏后的字符串，或错误
	Mask(input string, params map[string]interface{}) (string, error)

	// Type 返回算法类型标识
	Type() MaskingType
}

// SensitiveDetector 定义敏感数据识别接口
type SensitiveDetector interface {
	// Detect 识别输入是否包含敏感数据
	// input: 待检测字符串
	// 返回: 匹配的规则ID列表，是否命中
	Detect(ctx context.Context, input string) (ruleIDs []string, match bool)
}
