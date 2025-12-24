# DataVeil (数据面纱) 🛡️

[![Go Report Card](https://goreportcard.com/badge/github.com/hik/data-veil)](https://goreportcard.com/report/github.com/hik/data-veil)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

> **面向敏感数据的脱敏平台设计与实现**  
> *DataVeil: The ultimate data masking engine for Go.*

DataVeil 是一个高性能、符合《数据安全法》要求的敏感数据脱敏平台。它旨在解决企业在数据共享、测试开发、数据分析场景下的隐私泄露风险，提供**静态脱敏 (ETL)** 与 **动态脱敏 (API/Proxy)** 双重能力。

## 🌟 核心特性

*   **高性能引擎**: 基于 Go 语言 `regexp/syntax` 优化与 Goroutine 并发模型，单核处理能力超 10w QPS。
*   **格式保留加密 (FPE)**: 手机号脱敏后仍为 11 位数字，身份证脱敏后仍符合校验位规则，确保业务系统不崩溃。
*   **策略生命周期管理**: 支持 Draft -> Simulation -> Active 的策略灰度发布流程，拒绝“一刀切”导致事故。
*   **合规审计**: 全链路审计日志，防篡改设计，满足 DSG 合规要求。

## 🏗️ 架构设计

详见 [docs/TDD.md](./docs/TDD.md)

*   **技术栈**: Golang (Gin), GORM, Redis, MySQL 8.0
*   **核心组件**:
    *   **Core Engine**: 负责正则匹配与脱敏算法执行。
    *   **Rule Manager**: 策略配置与热加载。
    *   **Audit Collector**: 异步高吞吐审计日志收集。

## 🚀 快速开始

### 前置要求
*   Go 1.20+
*   Docker & Docker Compose

### 启动服务

```bash
# 1. 克隆仓库
git clone https://github.com/hik/data-veil.git
cd data-veil

# 2. 启动依赖设施 (MySQL, Redis)
make up 

# 3. 运行服务
go run main.go
```

## 📖 文档索引

*   [产品需求文档 (PRD)](./docs/PRD.md): 详细的功能定义与业务逻辑。
*   [架构设计文档 (TDD)](./docs/TDD.md): 数据库设计、接口定义与技术决策。
*   [开发手册 (Dev Manual)](./docs/DevManual.md): Step-by-Step 开发指南。

## ⚠️ 风险提示

本项目严格遵循“最小可用性破坏”原则，但在对接老旧业务系统时，请务必关注 **引用完整性** 与 **检索失效** 风险。详情请参阅 PRD 中的 [毒舌复核] 章节。

## 📄 License

Apache 2.0 License. See [LICENSE](./LICENSE) for details.
