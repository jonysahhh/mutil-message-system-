-- 插入默认角色
INSERT INTO roles (name, description) VALUES
('admin', '系统管理员，拥有所有权限'),
('operator', '系统操作员，可以管理消息和渠道'),
('viewer', '只读用户，只能查看数据');

-- 插入权限
INSERT INTO permissions (name, resource, action, description) VALUES
-- 用户管理权限
('user.create', 'user', 'create', '创建用户'),
('user.read', 'user', 'read', '查看用户'),
('user.update', 'user', 'update', '更新用户'),
('user.delete', 'user', 'delete', '删除用户'),

-- 角色管理权限
('role.create', 'role', 'create', '创建角色'),
('role.read', 'role', 'read', '查看角色'),
('role.update', 'role', 'update', '更新角色'),
('role.delete', 'role', 'delete', '删除角色'),

-- 消息管理权限
('message.create', 'message', 'create', '创建消息'),
('message.read', 'message', 'read', '查看消息'),
('message.update', 'message', 'update', '更新消息'),
('message.delete', 'message', 'delete', '删除消息'),
('message.resend', 'message', 'resend', '重发消息'),

-- 渠道管理权限
('channel.create', 'channel', 'create', '创建渠道'),
('channel.read', 'channel', 'read', '查看渠道'),
('channel.update', 'channel', 'update', '更新渠道'),
('channel.delete', 'channel', 'delete', '删除渠道'),
('channel.test', 'channel', 'test', '测试渠道'),

-- 路由规则权限
('routing.create', 'routing', 'create', '创建路由规则'),
('routing.read', 'routing', 'read', '查看路由规则'),
('routing.update', 'routing', 'update', '更新路由规则'),
('routing.delete', 'routing', 'delete', '删除路由规则'),

-- 模板管理权限
('template.create', 'template', 'create', '创建模板'),
('template.read', 'template', 'read', '查看模板'),
('template.update', 'template', 'update', '更新模板'),
('template.delete', 'template', 'delete', '删除模板'),

-- 系统配置权限
('config.read', 'config', 'read', '查看系统配置'),
('config.update', 'config', 'update', '更新系统配置'),

-- 监控权限
('monitor.read', 'monitor', 'read', '查看监控数据'),

-- 审计日志权限
('audit.read', 'audit', 'read', '查看审计日志');

-- 为管理员角色分配所有权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT 1, id FROM permissions;

-- 为操作员角色分配部分权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT 2, id FROM permissions 
WHERE name IN (
    'message.create', 'message.read', 'message.update', 'message.resend',
    'channel.read', 'channel.update', 'channel.test',
    'routing.create', 'routing.read', 'routing.update',
    'template.create', 'template.read', 'template.update',
    'monitor.read'
);

-- 为查看者角色分配只读权限
INSERT INTO role_permissions (role_id, permission_id)
SELECT 3, id FROM permissions 
WHERE action = 'read';

-- 插入默认管理员用户 (密码: admin123)
INSERT INTO users (id,username, email, password_hash, full_name, status) VALUES
(1,'admin', 'admin@example.com', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', '系统管理员', 'active');

-- 为管理员用户分配管理员角色
INSERT INTO user_roles (user_id, role_id) VALUES (1, 1);

-- 插入默认渠道配置
INSERT INTO channels (type, name, description, endpoint, auth_config, settings, max_concurrency, timeout, max_retries, enabled) VALUES
('email', '默认邮件渠道', 'SMTP邮件发送渠道', 'smtp.gmail.com:587', 
 '{"username": "", "password": "", "from": ""}', 
 '{"use_tls": true, "use_ssl": false}', 
 10, 30, 3, false),

('sms', '默认短信渠道', '阿里云短信服务', 'https://dysmsapi.aliyuncs.com', 
 '{"access_key": "", "secret_key": "", "region": "cn-hangzhou"}', 
 '{"sign_name": "", "template_code": ""}', 
 50, 15, 5, false),

('push', '默认推送渠道', '极光推送服务', 'https://api.jpush.cn', 
 '{"app_key": "", "master_secret": ""}', 
 '{"production": false}', 
 100, 10, 3, false),

('webhook', '默认Webhook渠道', 'HTTP Webhook发送', '', 
 '{"headers": {}}', 
 '{"method": "POST", "content_type": "application/json"}', 
 20, 30, 3, true);

-- 插入默认路由规则
INSERT INTO routing_rules (name, description, conditions, actions, priority, enabled) VALUES
('默认邮件路由', '所有邮件消息的默认路由规则', 
 '{"channel_type": {"eq": "email"}}', 
 '{"channels": [1], "strategy": "single"}', 
 100, true),

('默认短信路由', '所有短信消息的默认路由规则', 
 '{"channel_type": {"eq": "sms"}}', 
 '{"channels": [2], "strategy": "single"}', 
 100, true),

('默认推送路由', '所有推送消息的默认路由规则', 
 '{"channel_type": {"eq": "push"}}', 
 '{"channels": [3], "strategy": "single"}', 
 100, true),

('默认Webhook路由', '所有Webhook消息的默认路由规则', 
 '{"channel_type": {"eq": "webhook"}}', 
 '{"channels": [4], "strategy": "single"}', 
 100, true);

-- 插入默认消息模板
INSERT INTO templates (name, type, subject, content, variables, settings, status) VALUES
('用户注册欢迎邮件', 'email', '欢迎注册 {{.service_name}}', 
 '<h1>欢迎注册！</h1><p>亲爱的 {{.username}}，感谢您注册我们的服务。</p><p>您的账号已经创建成功，现在可以开始使用我们的服务了。</p>', 
 '{"username": "用户名", "service_name": "服务名称"}', 
 '{"content_type": "html"}', 'active'),

('订单确认短信', 'sms', '', 
 '您的订单 {{.order_id}} 已确认，金额 {{.amount}} 元，预计 {{.delivery_time}} 送达。', 
 '{"order_id": "订单号", "amount": "金额", "delivery_time": "送达时间"}', 
 '{}', 'active'),

('系统告警推送', 'push', '系统告警', 
 '{{.service_name}} 发生 {{.alert_level}} 级别告警：{{.message}}', 
 '{"service_name": "服务名", "alert_level": "告警级别", "message": "告警消息"}', 
 '{}', 'active'),

('Webhook通知', 'webhook', '', 
 '{"event": "{{.event}}", "data": {{.data}}, "timestamp": "{{.timestamp}}"}', 
 '{"event": "事件类型", "data": "数据", "timestamp": "时间戳"}', 
 '{"content_type": "application/json"}', 'active');

-- 插入系统配置
INSERT INTO system_configs (key, value, description, type, category) VALUES
('system.name', '多渠道消息转发系统', '系统名称', 'string', 'system'),
('system.version', '1.0.0', '系统版本', 'string', 'system'),
('message.default_priority', 'medium', '消息默认优先级', 'string', 'message'),
('message.max_retry_count', '3', '消息最大重试次数', 'number', 'message'),
('queue.default_workers', '10', '队列默认工作者数量', 'number', 'queue'),
('rate_limit.default_rpm', '1000', '默认每分钟请求限制', 'number', 'rate_limit'),
('notification.admin_email', 'admin@example.com', '管理员邮箱', 'string', 'notification'),
('monitoring.metrics_enabled', 'true', '是否启用监控指标', 'boolean', 'monitoring');
