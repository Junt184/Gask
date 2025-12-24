# 架构设计文档 (TDD)

## 1. 技术栈反思：Go vs Python

*   **性能优势**: Go 的 `regexp` 库基于 RE2 (自动机理论)，保证线性时间复杂度 $O(n)$，完全避免了 Python/Java (PCRE) 中可能出现的 **ReDoS (正则回溯攻击)** 导致 CPU 100% 的风险。在处理每秒万级 QPS 的动态脱敏时，Go 的 Goroutine 调度模型带来的延迟抖动远低于 Python 的 GIL 限制。
*   **开发成本**: Go 处理复杂文本确实繁琐，且缺乏 Python 丰富的 NLP 库。
*   **规避方案**:
    1.  **预编译**: 在系统启动或策略更新时，使用 `regexp.MustCompile` 预编译所有正则对象，严禁在热路径 (Hot Path) 中即时编译。
    2.  **避免反射滥用**: 尽量减少 `reflect` 包的使用。对于固定结构的 JSON，使用 `easyjson` 或 `fastjson`；对于动态结构，设计基于 `Interface{}` 的类型断言树，而非无脑反射。
    3.  **插件化**: 复杂逻辑不要硬写在 Go 里，引入 **CEL (Common Expression Language)** 或 **Lua** 作为规则脚本引擎，平衡性能与灵活性。

## 2. 数据流图 (Data Flow)

```mermaid
graph TD
    Client[业务客户端] -->|1. 请求带敏感数据| API_Gateway[API 网关/SDK]
    API_Gateway -->|2. 提取特征| Engine[核心脱敏引擎]
    
    subgraph Core_Engine
        Engine -->|2.1 获取策略| Cache[内存策略缓存]
        Cache --Miss/Expired--> DB[(MySQL 策略库)]
        Engine -->|2.2 识别敏感字段| Matcher[匹配器 (Regex/Tag)]
        Matcher -->|2.3 执行算法| Worker[算法执行器 (FPE/Hash/Replace)]
    end
    
    Worker -->|3. 脱敏结果| API_Gateway
    Worker -->|4. 异步日志| Audit_Queue[审计队列 (Channel)]
    Audit_Queue -->|5. 批量写入| Audit_DB[(MySQL 审计表)]
    API_Gateway -->|6. 返回安全数据| Client
```

## 3. 表结构设计 (MySQL 核心)

```sql
-- 策略表
CREATE TABLE masking_policies (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL COMMENT '策略名称',
    match_type TINYINT NOT NULL COMMENT '1:正则, 2:关键词, 3:Tag',
    match_expression TEXT NOT NULL COMMENT '匹配表达式',
    algo_type VARCHAR(50) NOT NULL COMMENT '算法类型: FPE, MASK, HASH',
    algo_params JSON COMMENT '算法参数: {"start":3, "end":4, "symbol":"*"}',
    status TINYINT DEFAULT 0 COMMENT '0:Draft, 1:Active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 敏感字段映射表 (用于静态脱敏或明确指定)
CREATE TABLE sensitive_fields (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    datasource_name VARCHAR(100) NOT NULL,
    table_name VARCHAR(100) NOT NULL,
    column_name VARCHAR(100) NOT NULL,
    policy_id BIGINT UNSIGNED NOT NULL,
    INDEX idx_schema (table_name, column_name)
);

-- 审计日志表 (高频写入，需考虑分表)
CREATE TABLE audit_logs (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    trace_id VARCHAR(64) NOT NULL,
    operator VARCHAR(50) NOT NULL COMMENT '调用方/用户',
    action_type VARCHAR(20) NOT NULL COMMENT 'STATIC/DYNAMIC',
    target_asset VARCHAR(255) NOT NULL COMMENT '表名或API路径',
    hit_policy_id BIGINT UNSIGNED,
    execution_time_ms INT UNSIGNED NOT NULL COMMENT '耗时',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_time (created_at)
);
```

## 4. 核心接口定义 (Interface)

```go
package core

import "context"

// SensitiveDetector 定义识别逻辑
type SensitiveDetector interface {
    // Detect 返回匹配的策略ID，如果未匹配返回 0
    Detect(ctx context.Context, input string) (policyID uint64, match bool)
}

// MaskingStrategy 定义脱敏算法策略模式
type MaskingStrategy interface {
    // Mask 执行脱敏
    // params: 算法所需的动态参数
    Mask(input string, params map[string]interface{}) (string, error)
    
    // Type 返回算法类型标识 (e.g., "FPE", "COVER")
    Type() string
}

// PolicyManager 定义策略管理（需支持热加载）
type PolicyManager interface {
    GetPolicy(id uint64) (*PolicyConfig, error)
    Refresh() error // 从 DB/Redis 重新加载策略
}
```

## 5. [风险警告]

> **失效场景**: 数据库设计未考虑 **大字段 (LOB)**。如果审计日志试图记录完整的请求/响应 Payload，当遇到 Base64 图片或长文本时，数据库 I/O 将瞬间打满，导致系统雪崩。**设计约束：审计表只记录 Payload 的 Hash 值或前 100 个字符，严禁存储全量数据。**
