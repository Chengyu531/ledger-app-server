-- =====================================================
-- 记账小程序数据库初始化脚本
-- 数据库: ledger_app
-- 字符集: utf8mb4
-- =====================================================

-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS `ledger_app` 
DEFAULT CHARACTER SET utf8mb4 
DEFAULT COLLATE utf8mb4_unicode_ci;

USE `ledger_app`;

-- =====================================================
-- 用户表
-- =====================================================
CREATE TABLE IF NOT EXISTS `users` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `username` varchar(50) NOT NULL COMMENT '用户名',
    `password` varchar(255) NOT NULL COMMENT '密码（加密存储）',
    `nickname` varchar(50) DEFAULT NULL COMMENT '昵称',
    `avatar` varchar(255) DEFAULT NULL COMMENT '头像URL',
    `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `deleted_at` datetime(3) DEFAULT NULL COMMENT '删除时间（软删除）',
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_users_username` (`username`),
    KEY `idx_users_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- =====================================================
-- 分类表
-- =====================================================
CREATE TABLE IF NOT EXISTS `categories` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
    `name` varchar(50) NOT NULL COMMENT '分类名称',
    `type` tinyint NOT NULL DEFAULT 1 COMMENT '类型：1=支出 2=收入',
    `icon` varchar(50) DEFAULT NULL COMMENT '图标',
    `color` varchar(20) DEFAULT NULL COMMENT '颜色值',
    `sort` int DEFAULT 0 COMMENT '排序（越小越靠前）',
    `is_system` tinyint(1) DEFAULT 0 COMMENT '是否系统分类：0=否 1=是',
    `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `deleted_at` datetime(3) DEFAULT NULL COMMENT '删除时间（软删除）',
    PRIMARY KEY (`id`),
    KEY `idx_categories_user_id` (`user_id`),
    KEY `idx_categories_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='分类表';

-- =====================================================
-- 账单表
-- =====================================================
CREATE TABLE IF NOT EXISTS `bills` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
    `category_id` bigint unsigned NOT NULL COMMENT '分类ID',
    `amount` decimal(12,2) NOT NULL COMMENT '金额',
    `type` tinyint NOT NULL COMMENT '类型：1=支出 2=收入',
    `source` tinyint NOT NULL DEFAULT 1 COMMENT '来源：1=日常 2=模板生成',
    `bill_date` varchar(10) NOT NULL COMMENT '账单日期 YYYY-MM-DD',
    `remark` varchar(500) DEFAULT NULL COMMENT '备注',
    `template_id` bigint unsigned DEFAULT NULL COMMENT '来源模板ID（模板生成时关联）',
    `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `deleted_at` datetime(3) DEFAULT NULL COMMENT '删除时间（软删除）',
    PRIMARY KEY (`id`),
    KEY `idx_bills_user_id` (`user_id`),
    KEY `idx_bills_category_id` (`category_id`),
    KEY `idx_bills_bill_date` (`bill_date`),
    KEY `idx_bills_template_id` (`template_id`),
    KEY `idx_bills_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_bills_category` FOREIGN KEY (`category_id`) REFERENCES `categories` (`id`) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='账单表';

-- =====================================================
-- 固定模板表
-- =====================================================
CREATE TABLE IF NOT EXISTS `templates` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
    `name` varchar(100) NOT NULL COMMENT '模板名称',
    `category_id` bigint unsigned NOT NULL COMMENT '分类ID',
    `amount` decimal(12,2) NOT NULL COMMENT '金额',
    `type` tinyint NOT NULL COMMENT '类型：1=支出 2=收入',
    `bill_day` int NOT NULL COMMENT '每月几号生成账单',
    `remark` varchar(500) DEFAULT NULL COMMENT '备注',
    `is_enabled` tinyint(1) DEFAULT 1 COMMENT '是否启用：0=否 1=是',
    `last_generated_month` varchar(7) DEFAULT NULL COMMENT '上次生成月份 YYYY-MM',
    `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `deleted_at` datetime(3) DEFAULT NULL COMMENT '删除时间（软删除）',
    PRIMARY KEY (`id`),
    KEY `idx_templates_user_id` (`user_id`),
    KEY `idx_templates_category_id` (`category_id`),
    KEY `idx_templates_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_templates_category` FOREIGN KEY (`category_id`) REFERENCES `categories` (`id`) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='固定模板表';

-- =====================================================
-- 预算表
-- =====================================================
CREATE TABLE IF NOT EXISTS `budgets` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
    `category_id` bigint unsigned NOT NULL COMMENT '分类ID',
    `limit_amount` decimal(12,2) NOT NULL COMMENT '预算限额',
    `spent_amount` decimal(12,2) DEFAULT 0.00 COMMENT '已支出金额',
    `income_amount` decimal(12,2) DEFAULT 0.00 COMMENT '已收入金额',
    `month` varchar(7) NOT NULL COMMENT '月份 YYYY-MM',
    `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `deleted_at` datetime(3) DEFAULT NULL COMMENT '删除时间（软删除）',
    PRIMARY KEY (`id`),
    KEY `idx_budgets_user_id` (`user_id`),
    KEY `idx_budgets_category_id` (`category_id`),
    KEY `idx_budgets_month` (`month`),
    KEY `idx_budgets_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_budgets_category` FOREIGN KEY (`category_id`) REFERENCES `categories` (`id`) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='预算表';

-- =====================================================
-- 初始化系统默认分类数据
-- =====================================================
INSERT INTO `categories` (`name`, `user_id`, `type`, `icon`, `color`, `sort`, `is_system`) VALUES
('餐饮', 0, 1, 'food', '#FF6B6B', 1, 1),
('交通', 0, 1, 'transport', '#4ECDC4', 2, 1),
('购物', 0, 1, 'shopping', '#FFE66D', 3, 1),
('娱乐', 0, 1, 'entertainment', '#A8E6CF', 4, 1),
('居住', 0, 1, 'home', '#C7CEEA', 5, 1),
('医疗', 0, 1, 'medical', '#FFB7B2', 6, 1),
('教育', 0, 1, 'education', '#9DD3CC', 7, 1),
('其他', 0, 1, 'other', '#B5EAD7', 8, 1),
('工资', 0, 2, 'salary', '#70D6FF', 1, 1),
('奖金', 0, 2, 'bonus', '#FFD93D', 2, 1),
('投资', 0, 2, 'investment', '#6BCB77', 3, 1),
('其他', 0, 2, 'other', '#B5EAD7', 4, 1);
