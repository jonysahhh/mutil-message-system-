-- 创建数据库（如果不存在）
SELECT 'CREATE DATABASE multi_message_system'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'multi_message_system')\gexec

-- 创建扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_stat_statements";
