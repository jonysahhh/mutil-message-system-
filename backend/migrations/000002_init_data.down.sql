-- 删除系统配置
DELETE FROM system_configs;

-- 删除模板
DELETE FROM templates;

-- 删除路由规则
DELETE FROM routing_rules;

-- 删除渠道
DELETE FROM channels;

-- 删除用户角色关联
DELETE FROM user_roles;

-- 删除用户
DELETE FROM users;

-- 删除角色权限关联
DELETE FROM role_permissions;

-- 删除权限
DELETE FROM permissions;

-- 删除角色
DELETE FROM roles;
