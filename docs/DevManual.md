# Step-by-Step 开发手册 (Agent 执行专用)

## Phase 1: 环境搭建与基础架构
*   **任务**: 初始化 Go Module，配置 Gin 骨架，编写 Docker Compose (MySQL 8.0, Redis 6.0)。集成 Zap 日志库和 Viper 配置库。
*   **准入条件**: 无。
*   **单元测试指标**:
    *   `make up` 能一键启动所有依赖容器。
    *   `/health` 接口返回 200 OK，并包含 DB 和 Redis 的连接状态检查。

## Phase 2: 核心引擎实现 (Core Engine)
*   **任务**: 实现 `MaskingStrategy` 接口的多个实现类 (Mask, Hash, FPE)。实现基于 `regexp` 的匹配器。
*   **准入条件**: 接口定义已冻结。
*   **单元测试指标**:
    *   **Benchmark**: 简单遮盖算法 (Replace) 性能需达到 **< 500ns/op**。
    *   **并发测试**: 在 100 Goroutine 并发下，脱敏结果无数据竞争 (Data Race)。
    *   **覆盖率**: 核心算法包测试覆盖率 > 90%。

## Phase 3: 持久化与管理 API
*   **任务**: 使用 GORM 实现 MySQL 交互。实现策略的 CRUD 接口。实现 Redis 缓存同步机制（Write-Through 或 Pub/Sub 通知）。
*   **准入条件**: 核心引擎已通过测试。
*   **单元测试指标**:
    *   创建策略后，能在 10ms 内从缓存层读取到。
    *   Mock DB 测试，确保事务回滚逻辑正确（如：创建策略成功但写入日志失败时）。

## Phase 4: 动态脱敏中间件与 API 接入
*   **任务**: 编写 Gin Middleware，拦截 Response Body，递归扫描 JSON 结构并执行脱敏。
*   **准入条件**: 策略管理 API 已调通。
*   **单元测试指标**:
    *   **复杂 JSON 测试**: 能够处理 3 层以上嵌套 JSON 的脱敏。
    *   **容错测试**: 当 Redis 挂掉时，中间件应降级为“直连 DB”或“放行/阻断”（根据配置），不能 Panic。

## Phase 5: 安全性加固与交付
*   **任务**: 审计日志异步写入优化 (Channel 缓冲)。API 鉴权 (JWT)。
*   **准入条件**: 全链路功能跑通。
*   **单元测试指标**:
    *   **压力测试**: 单机 QPS > 5000 (简单规则下)，P99 延迟增加 < 10ms。
    *   **内存泄漏检查**: 运行 `pprof`，确保在大流量下 Goroutine 数量稳定。

## [风险警告]

> **失效场景**: Phase 4 中，如果中间件使用了 `ioutil.ReadAll` 读取 Request/Response Body，对于上传文件接口将导致 OOM (内存溢出)。**必须对 Body 大小做限制，或者针对特定 Content-Type 跳过脱敏处理。**
