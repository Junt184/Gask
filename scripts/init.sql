-- 初始化数据库结构

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for masking_policies
-- ----------------------------
DROP TABLE IF EXISTS `masking_policies`;
CREATE TABLE `masking_policies` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL COMMENT '策略名称',
  `match_type` tinyint NOT NULL COMMENT '1:正则, 2:关键词, 3:Tag',
  `match_expression` text NOT NULL COMMENT '匹配表达式',
  `algo_type` varchar(50) NOT NULL COMMENT '算法类型: FPE, MASK, HASH',
  `algo_params` json DEFAULT NULL COMMENT '算法参数',
  `status` tinyint DEFAULT '0' COMMENT '0:Draft, 1:Active',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Table structure for sensitive_fields
-- ----------------------------
DROP TABLE IF EXISTS `sensitive_fields`;
CREATE TABLE `sensitive_fields` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `datasource_name` varchar(100) NOT NULL,
  `table_name` varchar(100) NOT NULL,
  `column_name` varchar(100) NOT NULL,
  `policy_id` bigint unsigned NOT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_schema` (`table_name`,`column_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- ----------------------------
-- Table structure for audit_logs
-- ----------------------------
DROP TABLE IF EXISTS `audit_logs`;
CREATE TABLE `audit_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `trace_id` varchar(64) NOT NULL,
  `operator` varchar(50) NOT NULL COMMENT '调用方/用户',
  `action_type` varchar(20) NOT NULL COMMENT 'STATIC/DYNAMIC',
  `target_asset` varchar(255) NOT NULL COMMENT '表名或API路径',
  `hit_policy_id` bigint unsigned DEFAULT NULL,
  `execution_time_ms` int unsigned NOT NULL COMMENT '耗时',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_time` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

SET FOREIGN_KEY_CHECKS = 1;
