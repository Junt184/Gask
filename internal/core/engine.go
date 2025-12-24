package core

import (
	"fmt"
	"sync"

	"github.com/hik/data-veil/pkg/core"
)

// Engine 核心脱敏引擎
type Engine struct {
	strategies map[core.MaskingType]core.MaskingStrategy
	mu         sync.RWMutex
}

func NewEngine() *Engine {
	return &Engine{
		strategies: make(map[core.MaskingType]core.MaskingStrategy),
	}
}

// RegisterStrategy 注册脱敏策略
func (e *Engine) RegisterStrategy(strategy core.MaskingStrategy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.strategies[strategy.Type()] = strategy
}

// ExecuteMask 执行脱敏
func (e *Engine) ExecuteMask(algoType core.MaskingType, input string, params map[string]interface{}) (string, error) {
	e.mu.RLock()
	strategy, ok := e.strategies[algoType]
	e.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("unknown masking strategy: %s", algoType)
	}

	return strategy.Mask(input, params)
}
