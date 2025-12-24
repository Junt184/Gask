package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/hik/data-veil/internal/core"
	"github.com/hik/data-veil/internal/core/detector"
	"github.com/hik/data-veil/internal/core/masking"
	"github.com/hik/data-veil/internal/model"
	"github.com/hik/data-veil/internal/service"
	pkgCore "github.com/hik/data-veil/pkg/core"
	"github.com/hik/data-veil/pkg/utils"
	"go.uber.org/zap"
)

// bodyWriter 用于捕获 Response Body
type bodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyWriter) Write(b []byte) (int, error) {
	return w.body.Write(b)
}

func (w bodyWriter) WriteString(s string) (int, error) {
	return w.body.WriteString(s)
}

// MaskingMiddleware 动态脱敏中间件
type MaskingMiddleware struct {
	engine    *core.Engine
	detector  *detector.RegexDetector
	policySvc service.PolicyService
	// 缓存策略ID -> 策略详情，避免频繁查库
	policyCache sync.Map
}

func NewMaskingMiddleware(svc service.PolicyService) *MaskingMiddleware {
	m := &MaskingMiddleware{
		engine:    core.NewEngine(),
		detector:  detector.NewRegexDetector(),
		policySvc: svc,
	}

	// 初始化核心策略 (Replace & Hash)
	m.engine.RegisterStrategy(masking.NewReplaceStrategy())
	m.engine.RegisterStrategy(masking.NewHashStrategy())

	// 预加载策略到探测器 (简单实现：启动时全量加载一次)
	// 在生产环境中，这里应该有一个定时任务或事件监听来刷新策略
	m.refreshPolicies()

	return m
}

func (m *MaskingMiddleware) refreshPolicies() {
	ctx := context.Background()
	policies, _, err := m.policySvc.ListPolicies(ctx, 1, 1000)
	if err != nil {
		utils.Logger.Error("Failed to load policies", zap.Error(err))
		return
	}

	for _, p := range policies {
		if p.MatchType == 1 { // Regex
			err := m.detector.AddRule(detector.RegexRule{
				ID:      fmtID(p.ID),
				Pattern: p.MatchExpression,
			})
			if err != nil {
				utils.Logger.Error("Invalid regex pattern", zap.String("pattern", p.MatchExpression), zap.Error(err))
				continue
			}
			m.policyCache.Store(fmtID(p.ID), p)
		}
	}
	utils.Logger.Info("Policies refreshed", zap.Int("count", len(policies)))
}

func (m *MaskingMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		bw := &bodyWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = bw

		c.Next()

		// 只处理 JSON 响应
		contentType := c.Writer.Header().Get("Content-Type")
		// 检查 Status Code，只处理 200 OK
		if c.Writer.Status() == http.StatusOK && (contentType == "application/json" || contentType == "application/json; charset=utf-8") {
			// 防御性编程：如果 Body 过大 (>1MB)，跳过脱敏以防止 OOM 和高延迟
			if bw.body.Len() > 1024*1024 {
				utils.Logger.Warn("Response body too large, skipping masking", zap.Int("size", bw.body.Len()))
				bw.ResponseWriter.Write(bw.body.Bytes())
				return
			}

			responseBody := bw.body.Bytes()

			// 1. 反序列化 (使用 UseNumber 防止精度丢失)
			var data interface{}
			decoder := json.NewDecoder(bytes.NewReader(responseBody))
			decoder.UseNumber()

			if err := decoder.Decode(&data); err == nil {
				// 2. 递归脱敏
				m.maskData(c.Request.Context(), data)

				// 3. 重新序列化
				if newBody, err := json.Marshal(data); err == nil {
					// 必须删除原有的 Content-Length，因为 Body 长度可能已改变
					c.Writer.Header().Del("Content-Length")
					bw.ResponseWriter.Write(newBody)
					return
				}
			}
		}

		// 如果不是 JSON 或处理失败，原样返回
		bw.ResponseWriter.Write(bw.body.Bytes())
	}
}

// 递归遍历并脱敏
func (m *MaskingMiddleware) maskData(ctx context.Context, data interface{}) {
	switch v := data.(type) {
	case map[string]interface{}:
		for k, val := range v {
			if strVal, ok := val.(string); ok {
				// 尝试脱敏字符串值
				v[k] = m.processString(ctx, strVal)
			} else {
				m.maskData(ctx, val)
			}
		}
	case []interface{}:
		for i, val := range v {
			if strVal, ok := val.(string); ok {
				v[i] = m.processString(ctx, strVal)
			} else {
				m.maskData(ctx, val)
			}
		}
	}
}

func (m *MaskingMiddleware) processString(ctx context.Context, input string) string {
	// 1. 检测敏感数据
	ruleIDs, match := m.detector.Detect(ctx, input)
	if !match || len(ruleIDs) == 0 {
		return input
	}

	// 2. 获取命中策略 (优先取第一个)
	ruleID := ruleIDs[0]
	val, ok := m.policyCache.Load(ruleID)
	if !ok {
		return input
	}
	policy := val.(model.MaskingPolicy)

	// 3. 解析参数并执行脱敏
	var params map[string]interface{}
	if len(policy.AlgoParams) > 0 {
		_ = json.Unmarshal(policy.AlgoParams, &params)
	}

	masked, err := m.engine.ExecuteMask(pkgCore.MaskingType(policy.AlgoType), input, params)
	if err != nil {
		utils.Logger.Warn("Masking execution failed", zap.Error(err))
		return input
	}

	return masked
}

func fmtID(id uint64) string {
	return utils.Uint64ToString(id)
}
