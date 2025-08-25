-- ========================================
-- 分库分表准备迁移
-- 移除外键约束，优化索引，为分库分表做准备
-- ========================================

-- 创建分片键函数
CREATE OR REPLACE FUNCTION get_shard_key(input_text TEXT) 
RETURNS INTEGER AS $$
BEGIN
    -- 使用简单的哈希算法计算分片键
    RETURN abs(hashtext(input_text)) % 1024;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- 为消息表添加分片键字段
ALTER TABLE messages ADD COLUMN IF NOT EXISTS shard_key INTEGER;

-- 更新现有数据的分片键
UPDATE messages SET shard_key = get_shard_key(recipient) WHERE shard_key IS NULL;

-- 为分片键创建索引
CREATE INDEX IF NOT EXISTS idx_messages_shard_key ON messages(shard_key);

-- 创建按时间分区的准备
-- 为消息表添加分区字段（年月）
ALTER TABLE messages ADD COLUMN IF NOT EXISTS partition_key VARCHAR(7);

-- 更新现有数据的分区键
UPDATE messages SET partition_key = to_char(created_at, 'YYYY-MM') WHERE partition_key IS NULL;

-- 为分区键创建索引
CREATE INDEX IF NOT EXISTS idx_messages_partition_key ON messages(partition_key);

-- 创建复合索引用于分片查询
CREATE INDEX IF NOT EXISTS idx_messages_shard_partition ON messages(shard_key, partition_key);

-- 为发送记录表添加分片支持
ALTER TABLE send_records ADD COLUMN IF NOT EXISTS shard_key INTEGER;
ALTER TABLE send_records ADD COLUMN IF NOT EXISTS partition_key VARCHAR(7);

-- 更新发送记录的分片键（基于message_id）
UPDATE send_records SET shard_key = get_shard_key(message_id::text) WHERE shard_key IS NULL;
UPDATE send_records SET partition_key = to_char(created_at, 'YYYY-MM') WHERE partition_key IS NULL;

-- 为发送记录创建分片索引
CREATE INDEX IF NOT EXISTS idx_send_records_shard_key ON send_records(shard_key);
CREATE INDEX IF NOT EXISTS idx_send_records_partition_key ON send_records(partition_key);
CREATE INDEX IF NOT EXISTS idx_send_records_shard_partition ON send_records(shard_key, partition_key);

-- 创建数据一致性检查函数
CREATE OR REPLACE FUNCTION check_data_consistency()
RETURNS TABLE(
    table_name TEXT,
    issue_type TEXT,
    issue_count BIGINT,
    description TEXT
) AS $$
BEGIN
    -- 检查用户角色关联的数据一致性
    RETURN QUERY
    SELECT 
        'user_roles'::TEXT,
        'orphaned_user_roles'::TEXT,
        COUNT(*)::BIGINT,
        'User roles without corresponding users'::TEXT
    FROM user_roles ur
    LEFT JOIN users u ON ur.user_id = u.id
    WHERE u.id IS NULL;

    RETURN QUERY
    SELECT 
        'user_roles'::TEXT,
        'orphaned_role_users'::TEXT,
        COUNT(*)::BIGINT,
        'User roles without corresponding roles'::TEXT
    FROM user_roles ur
    LEFT JOIN roles r ON ur.role_id = r.id
    WHERE r.id IS NULL;

    -- 检查角色权限关联的数据一致性
    RETURN QUERY
    SELECT 
        'role_permissions'::TEXT,
        'orphaned_role_permissions'::TEXT,
        COUNT(*)::BIGINT,
        'Role permissions without corresponding roles'::TEXT
    FROM role_permissions rp
    LEFT JOIN roles r ON rp.role_id = r.id
    WHERE r.id IS NULL;

    RETURN QUERY
    SELECT 
        'role_permissions'::TEXT,
        'orphaned_permission_roles'::TEXT,
        COUNT(*)::BIGINT,
        'Role permissions without corresponding permissions'::TEXT
    FROM role_permissions rp
    LEFT JOIN permissions p ON rp.permission_id = p.id
    WHERE p.id IS NULL;

    -- 检查消息表的数据一致性
    RETURN QUERY
    SELECT 
        'messages'::TEXT,
        'orphaned_message_channels'::TEXT,
        COUNT(*)::BIGINT,
        'Messages with invalid channel_id'::TEXT
    FROM messages m
    LEFT JOIN channels c ON m.channel_id = c.id
    WHERE m.channel_id IS NOT NULL AND c.id IS NULL;

    RETURN QUERY
    SELECT 
        'messages'::TEXT,
        'orphaned_message_templates'::TEXT,
        COUNT(*)::BIGINT,
        'Messages with invalid template_id'::TEXT
    FROM messages m
    LEFT JOIN templates t ON m.template_id = t.id
    WHERE m.template_id IS NOT NULL AND t.id IS NULL;

    -- 检查发送记录的数据一致性
    RETURN QUERY
    SELECT 
        'send_records'::TEXT,
        'orphaned_send_record_messages'::TEXT,
        COUNT(*)::BIGINT,
        'Send records with invalid message_id'::TEXT
    FROM send_records sr
    LEFT JOIN messages m ON sr.message_id = m.id
    WHERE m.id IS NULL;

    RETURN QUERY
    SELECT 
        'send_records'::TEXT,
        'orphaned_send_record_channels'::TEXT,
        COUNT(*)::BIGINT,
        'Send records with invalid channel_id'::TEXT
    FROM send_records sr
    LEFT JOIN channels c ON sr.channel_id = c.id
    WHERE c.id IS NULL;
END;
$$ LANGUAGE plpgsql;

-- 创建数据清理函数
CREATE OR REPLACE FUNCTION cleanup_orphaned_data()
RETURNS TABLE(
    table_name TEXT,
    action TEXT,
    affected_rows BIGINT
) AS $$
DECLARE
    deleted_count BIGINT;
BEGIN
    -- 清理孤立的用户角色关联
    DELETE FROM user_roles 
    WHERE user_id NOT IN (SELECT id FROM users);
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN QUERY SELECT 'user_roles'::TEXT, 'deleted_orphaned_users'::TEXT, deleted_count;

    DELETE FROM user_roles 
    WHERE role_id NOT IN (SELECT id FROM roles);
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN QUERY SELECT 'user_roles'::TEXT, 'deleted_orphaned_roles'::TEXT, deleted_count;

    -- 清理孤立的角色权限关联
    DELETE FROM role_permissions 
    WHERE role_id NOT IN (SELECT id FROM roles);
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN QUERY SELECT 'role_permissions'::TEXT, 'deleted_orphaned_roles'::TEXT, deleted_count;

    DELETE FROM role_permissions 
    WHERE permission_id NOT IN (SELECT id FROM permissions);
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN QUERY SELECT 'role_permissions'::TEXT, 'deleted_orphaned_permissions'::TEXT, deleted_count;

    -- 清理孤立的发送记录
    DELETE FROM send_records 
    WHERE message_id NOT IN (SELECT id FROM messages);
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN QUERY SELECT 'send_records'::TEXT, 'deleted_orphaned_messages'::TEXT, deleted_count;

    DELETE FROM send_records 
    WHERE channel_id NOT IN (SELECT id FROM channels);
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RETURN QUERY SELECT 'send_records'::TEXT, 'deleted_orphaned_channels'::TEXT, deleted_count;
END;
$$ LANGUAGE plpgsql;

-- 创建分片统计函数
CREATE OR REPLACE FUNCTION get_shard_statistics()
RETURNS TABLE(
    shard_key INTEGER,
    message_count BIGINT,
    send_record_count BIGINT,
    avg_processing_time NUMERIC,
    latest_message TIMESTAMP
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        m.shard_key,
        COUNT(m.id)::BIGINT as message_count,
        COUNT(sr.id)::BIGINT as send_record_count,
        AVG(m.processing_time)::NUMERIC as avg_processing_time,
        MAX(m.created_at) as latest_message
    FROM messages m
    LEFT JOIN send_records sr ON m.id = sr.message_id
    WHERE m.shard_key IS NOT NULL
    GROUP BY m.shard_key
    ORDER BY m.shard_key;
END;
$$ LANGUAGE plpgsql;

-- 创建分区统计函数
CREATE OR REPLACE FUNCTION get_partition_statistics()
RETURNS TABLE(
    partition_key VARCHAR(7),
    message_count BIGINT,
    send_record_count BIGINT,
    success_rate NUMERIC,
    avg_processing_time NUMERIC
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        m.partition_key,
        COUNT(m.id)::BIGINT as message_count,
        COUNT(sr.id)::BIGINT as send_record_count,
        CASE 
            WHEN COUNT(sr.id) > 0 THEN 
                (COUNT(CASE WHEN sr.status = 'success' THEN 1 END)::NUMERIC / COUNT(sr.id)::NUMERIC * 100)
            ELSE 0
        END as success_rate,
        AVG(m.processing_time)::NUMERIC as avg_processing_time
    FROM messages m
    LEFT JOIN send_records sr ON m.id = sr.message_id
    WHERE m.partition_key IS NOT NULL
    GROUP BY m.partition_key
    ORDER BY m.partition_key DESC;
END;
$$ LANGUAGE plpgsql;
