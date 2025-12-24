package detector

import (
	"context"
	"regexp"
	"sync"
)

// RegexRule 定义正则匹配规则
type RegexRule struct {
	ID          string
	Name        string
	Pattern     string
	Description string
	compiled    *regexp.Regexp
}

// RegexDetector 基于正则的敏感数据探测器
type RegexDetector struct {
	rules []RegexRule
	mu    sync.RWMutex
}

func NewRegexDetector() *RegexDetector {
	return &RegexDetector{
		rules: make([]RegexRule, 0),
	}
}

// AddRule 添加规则并预编译
func (d *RegexDetector) AddRule(rule RegexRule) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	re, err := regexp.Compile(rule.Pattern)
	if err != nil {
		return err
	}
	rule.compiled = re
	d.rules = append(d.rules, rule)
	return nil
}

// Detect 实现 SensitiveDetector 接口
func (d *RegexDetector) Detect(ctx context.Context, input string) ([]string, bool) {
	// 防御性编程：限制最大输入长度为 10KB，防止 ReDoS 或过大内存消耗
	const MaxInputLength = 10 * 1024
	if len(input) > MaxInputLength {
		// 截断或直接返回不匹配？
		// 为了安全，截断后继续匹配，或者记录日志。这里选择只检测前 10KB
		input = input[:MaxInputLength]
	}

	d.mu.RLock()
	defer d.mu.RUnlock()

	var matchedIDs []string

	for _, rule := range d.rules {
		// 检查 context 是否取消
		select {
		case <-ctx.Done():
			return nil, false
		default:
		}

		if rule.compiled.MatchString(input) {
			matchedIDs = append(matchedIDs, rule.ID)
		}
	}

	return matchedIDs, len(matchedIDs) > 0
}
