package masking

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReplaceStrategy(t *testing.T) {
	s := NewReplaceStrategy()

	tests := []struct {
		name     string
		input    string
		params   map[string]interface{}
		expected string
	}{
		{
			name:     "手机号脱敏",
			input:    "13812345678",
			params:   map[string]interface{}{"start": 3, "end": 4},
			expected: "138****5678",
		},
		{
			name:     "自定义符号",
			input:    "12345",
			params:   map[string]interface{}{"start": 1, "end": 1, "symbol": "#"},
			expected: "1###5",
		},
		{
			name:     "固定长度掩码",
			input:    "123456",
			params:   map[string]interface{}{"start": 1, "end": 1, "count": 2},
			expected: "1**6",
		},
		{
			name:     "参数越界-全脱敏",
			input:    "123",
			params:   map[string]interface{}{"start": 2, "end": 2},
			expected: "***",
		},
		{
			name:     "空输入",
			input:    "",
			params:   nil,
			expected: "",
		},
		{
			name:     "中文处理",
			input:    "张三丰",
			params:   map[string]interface{}{"start": 1, "end": 0},
			expected: "张**",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := s.Mask(tt.input, tt.params)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHashStrategy(t *testing.T) {
	s := NewHashStrategy()

	tests := []struct {
		name   string
		input  string
		params map[string]interface{}
		// 由于 Hash 结果较长，这里只验证是否生成了非空字符串，具体值可通过工具验证
		validate func(t *testing.T, result string)
	}{
		{
			name:   "MD5 Default",
			input:  "123456",
			params: nil,
			validate: func(t *testing.T, result string) {
				assert.Len(t, result, 32)
				// md5("123456") = e10adc3949ba59abbe56e057f20f883e
				assert.Equal(t, "e10adc3949ba59abbe56e057f20f883e", result)
			},
		},
		{
			name:   "SHA256 with Salt",
			input:  "123456",
			params: map[string]interface{}{"algo": "sha256", "salt": "somesalt"},
			validate: func(t *testing.T, result string) {
				assert.Len(t, result, 64)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := s.Mask(tt.input, tt.params)
			assert.NoError(t, err)
			tt.validate(t, result)
		})
	}
}
