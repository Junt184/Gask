package masking

import (
	"strings"
	"unicode/utf8"

	"github.com/hik/data-veil/pkg/core"
)

// ReplaceStrategy 实现字符替换/遮盖算法
// 参数:
// - start: 保留前几位 (int, default: 0)
// - end: 保留后几位 (int, default: 0)
// - symbol: 替换符号 (string, default: "*")
// - count: 替换符号的数量，如果为0则与被替换字符长度一致 (int, default: 0)
type ReplaceStrategy struct{}

func NewReplaceStrategy() *ReplaceStrategy {
	return &ReplaceStrategy{}
}

func (s *ReplaceStrategy) Type() core.MaskingType {
	return core.MaskReplace
}

func (s *ReplaceStrategy) Mask(input string, params map[string]interface{}) (string, error) {
	if input == "" {
		return "", nil
	}

	// 解析参数
	start := getIntParam(params, "start", 0)
	end := getIntParam(params, "end", 0)
	symbol := getStringParam(params, "symbol", "*")
	// 如果 count > 0，则中间固定替换为 count 个 symbol
	// 如果 count <= 0，则中间替换为实际长度个 symbol
	count := getIntParam(params, "count", 0)

	length := utf8.RuneCountInString(input)
	if start+end >= length {
		// 如果保留的部分超过了总长度，直接返回原串或者全脱敏？
		// 策略：优先保证安全，如果配置不当导致覆盖，则全脱敏
		// 但为了避免业务崩溃，这里选择返回原串可能不安全，选择全脱敏更安全
		// 修正策略：如果 start+end >= length，则全部脱敏
		start = 0
		end = 0
	}

	runes := []rune(input)

	// 构建结果
	var sb strings.Builder

	// 1. 写入前缀
	if start > 0 {
		sb.WriteString(string(runes[:start]))
	}

	// 2. 写入掩码
	maskLen := length - start - end
	if maskLen < 0 {
		maskLen = 0
	}

	if count > 0 {
		// 固定长度掩码
		for i := 0; i < count; i++ {
			sb.WriteString(symbol)
		}
	} else {
		// 保持长度掩码
		for i := 0; i < maskLen; i++ {
			sb.WriteString(symbol)
		}
	}

	// 3. 写入后缀
	if end > 0 {
		sb.WriteString(string(runes[length-end:]))
	}

	return sb.String(), nil
}

// 辅助函数
func getIntParam(params map[string]interface{}, key string, defaultVal int) int {
	if val, ok := params[key]; ok {
		switch v := val.(type) {
		case int:
			return v
		case float64:
			return int(v) // JSON unmarshal 默认为 float64
		}
	}
	return defaultVal
}

func getStringParam(params map[string]interface{}, key string, defaultVal string) string {
	if val, ok := params[key]; ok {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return defaultVal
}
