-- ========================================
-- 回滚分库分表准备迁移
-- ========================================

-- 删除分片统计函数
DROP FUNCTION IF EXISTS get_partition_statistics();
DROP FUNCTION IF EXISTS get_shard_statistics();
DROP FUNCTION IF EXISTS cleanup_orphaned_data();
DROP FUNCTION IF EXISTS check_data_consistency();

-- 删除分片相关索引
DROP INDEX IF EXISTS idx_send_records_shard_partition;
DROP INDEX IF EXISTS idx_send_records_partition_key;
DROP INDEX IF EXISTS idx_send_records_shard_key;
DROP INDEX IF EXISTS idx_messages_shard_partition;
DROP INDEX IF EXISTS idx_messages_partition_key;
DROP INDEX IF EXISTS idx_messages_shard_key;

-- 删除分片相关字段
ALTER TABLE send_records DROP COLUMN IF EXISTS partition_key;
ALTER TABLE send_records DROP COLUMN IF EXISTS shard_key;
ALTER TABLE messages DROP COLUMN IF EXISTS partition_key;
ALTER TABLE messages DROP COLUMN IF EXISTS shard_key;

-- 删除分片键函数
DROP FUNCTION IF EXISTS get_shard_key(TEXT);
