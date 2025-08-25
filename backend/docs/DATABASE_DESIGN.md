# 数据库设计文档 - 无外键约束架构

## 设计理念

本项目采用**无外键约束**的数据库设计，通过应用层逻辑保证数据一致性，为高性能和分库分表做准备。

## 核心优势

### 1. 性能优化
- **无外键检查开销**: 插入、更新、删除操作无需检查外键约束
- **并发性能提升**: 减少锁竞争，提高并发处理能力
- **批量操作优化**: 支持高效的批量插入和更新

### 2. 分库分表友好
- **跨库关联**: 避免跨数据库的外键约束问题
- **数据迁移**: 简化分片间的数据迁移过程
- **扩展性**: 支持水平扩展和垂直扩展

### 3. 运维便利
- **备份恢复**: 简化数据备份和恢复流程
- **数据修复**: 便于处理数据不一致问题
- **监控告警**: 通过应用层监控数据质量

## 数据一致性保障

### 1. 应用层约束
```go
// 示例：在Service层保证数据一致性
func (s *MessageService) CreateMessage(ctx context.Context, req *CreateMessageRequest) error {
    // 验证渠道是否存在
    if req.ChannelID != nil {
        if _, err := s.channelRepo.GetByID(ctx, *req.ChannelID); err != nil {
            return errors.New("invalid channel_id")
        }
    }
    
    // 验证模板是否存在
    if req.TemplateID != nil {
        if _, err := s.templateRepo.GetByID(ctx, *req.TemplateID); err != nil {
            return errors.New("invalid template_id")
        }
    }
    
    // 创建消息
    return s.messageRepo.Create(ctx, message)
}
```

### 2. 数据验证函数
```sql
-- 使用数据库函数检查数据一致性
SELECT * FROM check_data_consistency();

-- 清理孤立数据
SELECT * FROM cleanup_orphaned_data();
```

### 3. 定期数据校验
- 定时任务检查数据完整性
- 监控孤立数据并及时清理
- 生成数据质量报告

## 分片策略

### 1. 分片键设计
```sql
-- 基于用户标识的分片键
shard_key = hash(recipient) % 1024
```

### 2. 分区策略
```sql
-- 按时间分区（年月）
partition_key = 'YYYY-MM'
```

### 3. 路由规则
- **消息表**: 按接收者分片 + 按时间分区
- **发送记录**: 跟随消息分片
- **用户数据**: 按用户ID分片
- **配置数据**: 全局表（不分片）

## 索引策略

### 1. 单列索引
```sql
-- 高频查询字段
CREATE INDEX idx_messages_status ON messages(status);
CREATE INDEX idx_messages_recipient ON messages(recipient);
CREATE INDEX idx_messages_created_at ON messages(created_at);
```

### 2. 复合索引
```sql
-- 常见查询组合
CREATE INDEX idx_messages_status_created_at ON messages(status, created_at);
CREATE INDEX idx_messages_channel_type_status ON messages(channel_type, status);
```

### 3. 分片索引
```sql
-- 分片查询优化
CREATE INDEX idx_messages_shard_key ON messages(shard_key);
CREATE INDEX idx_messages_shard_partition ON messages(shard_key, partition_key);
```

## 表结构设计

### 1. 核心业务表

#### 用户表 (users)
- **分片策略**: 按user_id分片
- **关键索引**: username, email, status
- **数据量预估**: 10万-100万

#### 消息表 (messages)
- **分片策略**: 按recipient分片 + 时间分区
- **关键索引**: status, recipient, created_at
- **数据量预估**: 千万级别

#### 发送记录表 (send_records)
- **分片策略**: 跟随消息表
- **关键索引**: message_id, status, created_at
- **数据量预估**: 千万级别

### 2. 配置表

#### 渠道表 (channels)
- **分片策略**: 全局表
- **关键索引**: type, status, name
- **数据量预估**: 数百条

#### 模板表 (templates)
- **分片策略**: 全局表
- **关键索引**: type, status, name
- **数据量预估**: 数千条

### 3. 关联表

#### 用户角色关联 (user_roles)
- **分片策略**: 按user_id分片
- **关键索引**: user_id, role_id
- **数据量预估**: 数十万

## 查询优化

### 1. 常见查询模式
```sql
-- 按状态查询消息（使用索引）
SELECT * FROM messages WHERE status = 'pending' ORDER BY created_at;

-- 按接收者查询消息（使用分片键）
SELECT * FROM messages WHERE recipient = 'user@example.com';

-- 统计查询（使用复合索引）
SELECT status, COUNT(*) FROM messages 
WHERE created_at >= '2024-01-01' 
GROUP BY status;
```

### 2. 分页查询优化
```sql
-- 使用游标分页（推荐）
SELECT * FROM messages 
WHERE created_at < '2024-01-01 12:00:00' 
ORDER BY created_at DESC 
LIMIT 100;

-- 避免大偏移量分页
-- SELECT * FROM messages OFFSET 10000 LIMIT 100; -- 不推荐
```

### 3. 跨表查询优化
```go
// 应用层JOIN（推荐）
messages := messageRepo.GetByStatus(ctx, "pending")
channelIDs := extractChannelIDs(messages)
channels := channelRepo.GetByIDs(ctx, channelIDs)
result := combineMessagesWithChannels(messages, channels)
```

## 监控指标

### 1. 性能指标
- 查询响应时间
- 并发连接数
- 锁等待时间
- 索引使用率

### 2. 数据质量指标
- 孤立数据数量
- 数据一致性检查结果
- 分片数据分布均匀度

### 3. 业务指标
- 消息处理量
- 成功率统计
- 渠道使用情况

## 运维建议

### 1. 数据备份
```bash
# 按表备份（支持并行）
pg_dump -t messages_2024_01 dbname > messages_2024_01.sql
pg_dump -t messages_2024_02 dbname > messages_2024_02.sql
```

### 2. 数据清理
```sql
-- 定期清理历史数据
DELETE FROM messages WHERE created_at < NOW() - INTERVAL '1 year';
DELETE FROM send_records WHERE created_at < NOW() - INTERVAL '1 year';
```

### 3. 索引维护
```sql
-- 定期重建索引
REINDEX INDEX idx_messages_status;
REINDEX INDEX idx_messages_created_at;

-- 分析表统计信息
ANALYZE messages;
ANALYZE send_records;
```

## 迁移策略

### 1. 从外键约束迁移
1. 备份现有数据
2. 删除外键约束
3. 创建替代索引
4. 更新应用代码
5. 验证数据一致性

### 2. 分库分表迁移
1. 创建分片键和分区键
2. 按分片规则迁移数据
3. 更新应用路由逻辑
4. 验证分片效果
5. 清理原始数据

## 最佳实践

### 1. 开发规范
- 在Service层实现数据一致性检查
- 使用事务保证操作原子性
- 避免跨分片的复杂查询
- 合理使用缓存减少数据库压力

### 2. 测试策略
- 单元测试覆盖数据一致性逻辑
- 集成测试验证跨表操作
- 性能测试评估查询效率
- 压力测试验证并发能力

### 3. 监控告警
- 设置数据质量监控
- 配置性能阈值告警
- 建立数据修复流程
- 定期生成健康报告

通过以上设计，我们构建了一个高性能、可扩展、易维护的无外键约束数据库架构，为系统的长期发展奠定了坚实基础。
