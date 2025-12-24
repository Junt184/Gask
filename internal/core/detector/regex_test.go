package detector

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegexDetector(t *testing.T) {
	d := NewRegexDetector()

	// 添加规则
	err := d.AddRule(RegexRule{
		ID:      "PHONE",
		Pattern: `1[3-9]\d{9}`,
	})
	assert.NoError(t, err)

	err = d.AddRule(RegexRule{
		ID:      "EMAIL",
		Pattern: `[\w.]+@\w+\.\w+`,
	})
	assert.NoError(t, err)

	tests := []struct {
		name          string
		input         string
		expectedMatch bool
		expectedIDs   []string
	}{
		{
			name:          "匹配手机号",
			input:         "我的手机是13800138000",
			expectedMatch: true,
			expectedIDs:   []string{"PHONE"},
		},
		{
			name:          "匹配邮箱",
			input:         "contact@example.com",
			expectedMatch: true,
			expectedIDs:   []string{"EMAIL"},
		},
		{
			name:          "混合匹配",
			input:         "电话13912345678, 邮箱test@test.com",
			expectedMatch: true,
			expectedIDs:   []string{"PHONE", "EMAIL"},
		},
		{
			name:          "无匹配",
			input:         "普通文本",
			expectedMatch: false,
			expectedIDs:   nil,
		},
		{
			name:          "超长文本截断测试",
			input:         "13800138000" + makeString(20000), // 超过 10KB
			expectedMatch: true,                              // 头部包含手机号，应该匹配
			expectedIDs:   []string{"PHONE"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ids, match := d.Detect(context.Background(), tt.input)
			assert.Equal(t, tt.expectedMatch, match)
			if tt.expectedMatch {
				assert.ElementsMatch(t, tt.expectedIDs, ids)
			}
		})
	}
}

func makeString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
