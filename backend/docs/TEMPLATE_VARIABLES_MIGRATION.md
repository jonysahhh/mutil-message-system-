# 模板变量格式迁移指南

## 概述

本文档说明如何将模板表的`variables`字段从旧格式迁移到新的结构化格式。

## 新的变量格式

### 旧格式 (JSON对象)
```json
{
  "order_id": "订单ID",
  "amount": "金额",
  "delivery_time": "送达时间"
}
```

### 新格式 (JSON数组)
```json
[
  {
    "key": ".order_id",
    "value": "订单id",
    "example": "ORD20241212001"
  },
  {
    "key": ".amount",
    "value": "总数",
    "example": "¥99.00"
  },
  {
    "key": ".delivery_time",
    "value": "时间",
    "example": "2024-12-12 10:30:00"
  }
]
```

## 数据结构变更

### Go结构体定义

```go
// 新的变量定义
type TemplateVariable struct {
    Key     string `json:"key" binding:"required"`     // 变量键名，如 ".order_id"
    Value   string `json:"value" binding:"required"`   // 变量描述，如 "订单id"
    Example string `json:"example" binding:"required"` // 示例值，如 "ORD20241212001"
}

// 变量列表类型
type TemplateVariables []TemplateVariable

// 模板结构体更新
type Template struct {
    // ... 其他字段
    Variables TemplateVariables `json:"variables" gorm:"type:jsonb;serializer:json"`
    // ... 其他字段
}
```

### 数据库字段

数据库中的`variables`字段仍然是`jsonb`类型，但存储的JSON结构发生了变化：

```sql
-- 字段定义保持不变
ALTER TABLE templates ALTER COLUMN variables TYPE jsonb;

-- 但JSON内容格式改变了
-- 旧格式: {"key1": "value1", "key2": "value2"}
-- 新格式: [{"key": ".key1", "value": "描述1", "example": "示例1"}]
```

## 迁移步骤

### 1. 备份现有数据

```sql
-- 创建备份表
CREATE TABLE templates_backup AS SELECT * FROM templates;

-- 或者导出数据
pg_dump -t templates your_database > templates_backup.sql
```

### 2. 数据迁移脚本

创建迁移脚本来转换现有数据：

```sql
-- 迁移脚本示例
UPDATE templates 
SET variables = (
    SELECT jsonb_agg(
        jsonb_build_object(
            'key', '.' || key,
            'value', value::text,
            'example', CASE 
                WHEN key = 'order_id' THEN 'ORD20241212001'
                WHEN key = 'amount' THEN '¥99.00'
                WHEN key = 'delivery_time' THEN '2024-12-12 10:30:00'
                ELSE 'example_value'
            END
        )
    )
    FROM jsonb_each_text(variables) AS kv(key, value)
)
WHERE variables IS NOT NULL 
AND jsonb_typeof(variables) = 'object';
```

### 3. Go代码迁移工具

```go
package main

import (
    "encoding/json"
    "fmt"
    "gorm.io/gorm"
    "multi-message-system/internal/model"
)

// 迁移工具函数
func MigrateTemplateVariables(db *gorm.DB) error {
    // 查询所有需要迁移的模板
    var templates []model.Template
    if err := db.Find(&templates).Error; err != nil {
        return fmt.Errorf("failed to fetch templates: %w", err)
    }

    for _, template := range templates {
        // 检查是否需要迁移
        if needsMigration(template.Variables) {
            newVariables, err := migrateVariables(template.Variables)
            if err != nil {
                fmt.Printf("Failed to migrate template %d: %v\n", template.ID, err)
                continue
            }

            // 更新模板
            template.Variables = newVariables
            if err := db.Save(&template).Error; err != nil {
                fmt.Printf("Failed to save template %d: %v\n", template.ID, err)
                continue
            }

            fmt.Printf("Migrated template %d: %s\n", template.ID, template.Name)
        }
    }

    return nil
}

// 检查是否需要迁移
func needsMigration(variables model.TemplateVariables) bool {
    // 如果variables为空或已经是新格式，则不需要迁移
    return len(variables) == 0 || (len(variables) > 0 && variables[0].Key == "")
}

// 迁移变量格式
func migrateVariables(oldVariables model.TemplateVariables) (model.TemplateVariables, error) {
    // 这里需要根据实际的旧数据格式来实现转换逻辑
    // 示例实现：
    var newVariables model.TemplateVariables
    
    // 如果是从map[string]interface{}格式迁移
    // 需要根据实际情况调整
    
    return newVariables, nil
}
```

## API接口更新

### 创建模板API

```json
POST /api/v1/templates
{
  "name": "订单确认通知",
  "type": "email",
  "subject": "订单确认 - {{.order_id}}",
  "content": "您的订单 {{.order_id}} 已确认，金额 {{.amount}}",
  "variables": [
    {
      "key": ".order_id",
      "value": "订单ID",
      "example": "ORD20241212001"
    },
    {
      "key": ".amount",
      "value": "订单金额",
      "example": "¥99.00"
    }
  ],
  "category": "order",
  "status": "active"
}
```

### 响应格式

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "订单确认通知",
    "type": "email",
    "subject": "订单确认 - {{.order_id}}",
    "content": "您的订单 {{.order_id}} 已确认，金额 {{.amount}}",
    "variables": [
      {
        "key": ".order_id",
        "value": "订单ID",
        "example": "ORD20241212001"
      },
      {
        "key": ".amount",
        "value": "订单金额",
        "example": "¥99.00"
      }
    ],
    "category": "order",
    "status": "active",
    "created_at": "2024-12-12T10:30:00Z",
    "updated_at": "2024-12-12T10:30:00Z"
  }
}
```

## 新功能特性

### 1. 变量验证

```go
// 验证变量格式
if err := template.Variables.Validate(); err != nil {
    return fmt.Errorf("invalid variables: %w", err)
}
```

### 2. 变量查找

```go
// 根据键名查找变量
orderVar := template.GetVariableByKey(".order_id")
if orderVar != nil {
    fmt.Printf("Found: %s = %s\n", orderVar.Key, orderVar.Value)
}
```

### 3. 格式转换

```go
// 转换为简单映射（用于模板渲染）
renderData := template.Variables.ToMap()

// 转换为详细映射（用于API响应）
detailData := template.Variables.ToDetailMap()
```

### 4. 获取变量键名

```go
// 获取所有变量键名
keys := template.Variables.Keys()
fmt.Printf("Available variables: %v\n", keys)
```

## 向后兼容性

为了保持向后兼容，提供了以下方法：

```go
// 获取变量的映射格式（向后兼容）
func (t *Template) GetVariablesMap() map[string]interface{} {
    result := make(map[string]interface{})
    for _, variable := range t.Variables {
        result[variable.Key] = map[string]interface{}{
            "value":   variable.Value,
            "example": variable.Example,
        }
    }
    return result
}
```

## 测试验证

### 1. 单元测试

```go
func TestTemplateVariables(t *testing.T) {
    variables := model.TemplateVariables{
        {Key: ".test", Value: "测试", Example: "test_value"},
    }
    
    // 测试验证
    assert.NoError(t, variables.Validate())
    
    // 测试转换
    m := variables.ToMap()
    assert.Equal(t, "test_value", m[".test"])
    
    // 测试查找
    v := variables.GetByKey(".test")
    assert.NotNil(t, v)
    assert.Equal(t, "测试", v.Value)
}
```

### 2. 集成测试

```go
func TestTemplateAPI(t *testing.T) {
    // 测试创建模板
    template := &model.TemplateRequest{
        Name: "测试模板",
        Type: model.ChannelTypeEmail,
        Variables: model.TemplateVariables{
            {Key: ".name", Value: "姓名", Example: "张三"},
        },
    }
    
    // 发送API请求
    resp := testCreateTemplate(template)
    assert.Equal(t, 200, resp.Code)
    
    // 验证响应
    var result model.Template
    json.Unmarshal(resp.Body.Bytes(), &result)
    assert.Equal(t, 1, len(result.Variables))
    assert.Equal(t, ".name", result.Variables[0].Key)
}
```

## 注意事项

1. **数据备份**: 迁移前务必备份现有数据
2. **分批迁移**: 对于大量数据，建议分批进行迁移
3. **验证测试**: 迁移后进行充分的功能测试
4. **回滚计划**: 准备回滚方案以防迁移失败
5. **API版本**: 考虑API版本控制以支持新旧格式

## 常见问题

### Q: 迁移后旧的API调用会失败吗？
A: 不会，我们提供了向后兼容的方法来处理旧格式的数据。

### Q: 如何处理现有的模板内容？
A: 模板内容中的变量占位符格式保持不变，如`{{.order_id}}`。

### Q: 新格式有什么优势？
A: 新格式提供了更丰富的元数据，包括变量描述和示例值，便于前端展示和用户理解。

### Q: 如何验证迁移是否成功？
A: 可以通过API查询模板，检查variables字段是否为新的数组格式，并且包含key、value、example三个字段。
