package unit

import (
	"encoding/json"
	"fmt"
	"testing"

	"multi-message-system/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateVariable(t *testing.T) {
	t.Run("Valid TemplateVariable", func(t *testing.T) {
		variable := model.TemplateVariable{
			Key:     ".order_id",
			Value:   "订单ID",
			Example: "ORD20241212001",
		}

		assert.Equal(t, ".order_id", variable.Key)
		assert.Equal(t, "订单ID", variable.Value)
		assert.Equal(t, "ORD20241212001", variable.Example)
	})
}

func TestTemplateVariables(t *testing.T) {
	variables := model.TemplateVariables{
		{
			Key:     ".order_id",
			Value:   "订单ID",
			Example: "ORD20241212001",
		},
		{
			Key:     ".amount",
			Value:   "金额",
			Example: "¥99.00",
		},
		{
			Key:     ".customer_name",
			Value:   "客户姓名",
			Example: "张三",
		},
	}

	t.Run("Validate - Success", func(t *testing.T) {
		err := variables.Validate()
		assert.NoError(t, err)
	})

	t.Run("ToMap", func(t *testing.T) {
		result := variables.ToMap()
		expected := map[string]interface{}{
			".order_id":      "ORD20241212001",
			".amount":        "¥99.00",
			".customer_name": "张三",
		}
		assert.Equal(t, expected, result)
	})

	t.Run("ToDetailMap", func(t *testing.T) {
		result := variables.ToDetailMap()
		assert.Len(t, result, 3)

		orderDetail := result[".order_id"].(map[string]interface{})
		assert.Equal(t, "订单ID", orderDetail["value"])
		assert.Equal(t, "ORD20241212001", orderDetail["example"])
	})

	t.Run("GetByKey - Found", func(t *testing.T) {
		variable := variables.GetByKey(".order_id")
		require.NotNil(t, variable)
		assert.Equal(t, ".order_id", variable.Key)
		assert.Equal(t, "订单ID", variable.Value)
		assert.Equal(t, "ORD20241212001", variable.Example)
	})

	t.Run("GetByKey - Not Found", func(t *testing.T) {
		variable := variables.GetByKey(".not_exist")
		assert.Nil(t, variable)
	})

	t.Run("Keys", func(t *testing.T) {
		keys := variables.Keys()
		expected := []string{".order_id", ".amount", ".customer_name"}
		assert.Equal(t, expected, keys)
	})
}

func TestTemplateVariablesValidation(t *testing.T) {
	t.Run("Empty Key", func(t *testing.T) {
		variables := model.TemplateVariables{
			{Key: "", Value: "测试", Example: "test"},
		}
		err := variables.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "variable key cannot be empty")
	})

	t.Run("Empty Value", func(t *testing.T) {
		variables := model.TemplateVariables{
			{Key: ".test", Value: "", Example: "test"},
		}
		err := variables.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "variable value cannot be empty")
	})

	t.Run("Empty Example", func(t *testing.T) {
		variables := model.TemplateVariables{
			{Key: ".test", Value: "测试", Example: ""},
		}
		err := variables.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "variable example cannot be empty")
	})

	t.Run("Duplicate Key", func(t *testing.T) {
		variables := model.TemplateVariables{
			{Key: ".test", Value: "测试1", Example: "test1"},
			{Key: ".test", Value: "测试2", Example: "test2"},
		}
		err := variables.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate variable key")
	})

	t.Run("Empty Variables", func(t *testing.T) {
		variables := model.TemplateVariables{}
		err := variables.Validate()
		assert.NoError(t, err) // 空变量列表应该是有效的
	})
}

func TestTemplate(t *testing.T) {
	variables := model.TemplateVariables{
		{
			Key:     ".order_id",
			Value:   "订单ID",
			Example: "ORD20241212001",
		},
		{
			Key:     ".amount",
			Value:   "金额",
			Example: "¥99.00",
		},
	}

	template := &model.Template{
		Name:      "订单确认通知",
		Type:      model.ChannelTypeEmail,
		Subject:   "订单确认 - {{.order_id}}",
		Content:   "您的订单 {{.order_id}} 已确认，金额 {{.amount}}",
		Variables: variables,
		Category:  "order",
		Status:    model.TemplateStatusActive,
	}

	t.Run("GetVariables", func(t *testing.T) {
		result := template.GetVariables()
		assert.Len(t, result, 2)
		assert.Equal(t, variables, result)
	})

	t.Run("GetVariablesMap", func(t *testing.T) {
		result := template.GetVariablesMap()
		assert.Len(t, result, 2)

		orderVar := result[".order_id"].(map[string]interface{})
		assert.Equal(t, "订单ID", orderVar["value"])
		assert.Equal(t, "ORD20241212001", orderVar["example"])
	})

	t.Run("GetVariableByKey", func(t *testing.T) {
		variable := template.GetVariableByKey(".order_id")
		require.NotNil(t, variable)
		assert.Equal(t, ".order_id", variable.Key)
		assert.Equal(t, "订单ID", variable.Value)
	})

	t.Run("GetVariableByKey - Not Found", func(t *testing.T) {
		variable := template.GetVariableByKey(".not_exist")
		assert.Nil(t, variable)
	})

	t.Run("Empty Variables", func(t *testing.T) {
		emptyTemplate := &model.Template{
			Name:      "空模板",
			Variables: nil,
		}

		result := emptyTemplate.GetVariables()
		assert.Len(t, result, 0)

		resultMap := emptyTemplate.GetVariablesMap()
		assert.Len(t, resultMap, 0)
	})
}

func TestTemplateRequest(t *testing.T) {
	variables := model.TemplateVariables{
		{
			Key:     ".user_name",
			Value:   "用户名",
			Example: "张三",
		},
	}

	request := &model.TemplateRequest{
		Name:      "用户通知",
		Type:      model.ChannelTypeSMS,
		Content:   "您好 {{.user_name}}",
		Variables: variables,
		Status:    model.TemplateStatusDraft,
		Category:  "notification",
	}

	t.Run("Valid Request", func(t *testing.T) {
		assert.Equal(t, "用户通知", request.Name)
		assert.Equal(t, model.ChannelTypeSMS, request.Type)
		assert.Len(t, request.Variables, 1)
		assert.Equal(t, ".user_name", request.Variables[0].Key)
	})

	t.Run("JSON Serialization", func(t *testing.T) {
		jsonData, err := json.Marshal(request)
		require.NoError(t, err)

		var decoded model.TemplateRequest
		err = json.Unmarshal(jsonData, &decoded)
		require.NoError(t, err)

		assert.Equal(t, request.Name, decoded.Name)
		assert.Equal(t, request.Type, decoded.Type)
		assert.Len(t, decoded.Variables, 1)
		assert.Equal(t, ".user_name", decoded.Variables[0].Key)
		assert.Equal(t, "用户名", decoded.Variables[0].Value)
		assert.Equal(t, "张三", decoded.Variables[0].Example)
	})
}

func TestJSONSerialization(t *testing.T) {
	t.Run("TemplateVariables JSON", func(t *testing.T) {
		variables := model.TemplateVariables{
			{
				Key:     ".order_id",
				Value:   "订单ID",
				Example: "ORD20241212001",
			},
			{
				Key:     ".amount",
				Value:   "金额",
				Example: "¥99.00",
			},
		}

		// 序列化
		jsonData, err := json.Marshal(variables)
		require.NoError(t, err)

		expectedJSON := `[{"key":".order_id","value":"订单ID","example":"ORD20241212001"},{"key":".amount","value":"金额","example":"¥99.00"}]`
		assert.JSONEq(t, expectedJSON, string(jsonData))

		// 反序列化
		var decoded model.TemplateVariables
		err = json.Unmarshal(jsonData, &decoded)
		require.NoError(t, err)

		assert.Len(t, decoded, 2)
		assert.Equal(t, ".order_id", decoded[0].Key)
		assert.Equal(t, "订单ID", decoded[0].Value)
		assert.Equal(t, "ORD20241212001", decoded[0].Example)
	})

	t.Run("Template JSON", func(t *testing.T) {
		variables := model.TemplateVariables{
			{
				Key:     ".name",
				Value:   "姓名",
				Example: "张三",
			},
		}

		template := &model.Template{
			Name:      "测试模板",
			Type:      model.ChannelTypeEmail,
			Subject:   "Hello {{.name}}",
			Content:   "Hello {{.name}}, welcome!",
			Variables: variables,
			Category:  "test",
			Status:    model.TemplateStatusActive,
		}

		// 序列化
		jsonData, err := json.Marshal(template)
		require.NoError(t, err)

		// 反序列化
		var decoded model.Template
		err = json.Unmarshal(jsonData, &decoded)
		require.NoError(t, err)

		assert.Equal(t, template.Name, decoded.Name)
		assert.Equal(t, template.Type, decoded.Type)
		assert.Len(t, decoded.Variables, 1)
		assert.Equal(t, ".name", decoded.Variables[0].Key)
		assert.Equal(t, "姓名", decoded.Variables[0].Value)
		assert.Equal(t, "张三", decoded.Variables[0].Example)
	})
}

func TestComplexScenarios(t *testing.T) {
	t.Run("Large Variable Set", func(t *testing.T) {
		variables := model.TemplateVariables{}

		// 创建大量变量
		for i := 0; i < 100; i++ {
			variables = append(variables, model.TemplateVariable{
				Key:     fmt.Sprintf(".var_%d", i),
				Value:   fmt.Sprintf("变量%d", i),
				Example: fmt.Sprintf("example_%d", i),
			})
		}

		// 验证
		err := variables.Validate()
		assert.NoError(t, err)

		// 测试查找性能
		variable := variables.GetByKey(".var_50")
		require.NotNil(t, variable)
		assert.Equal(t, ".var_50", variable.Key)

		// 测试转换
		varMap := variables.ToMap()
		assert.Len(t, varMap, 100)
		assert.Equal(t, "example_50", varMap[".var_50"])
	})

	t.Run("Unicode Variables", func(t *testing.T) {
		variables := model.TemplateVariables{
			{
				Key:     ".用户名",
				Value:   "用户姓名",
				Example: "张三",
			},
			{
				Key:     ".产品名称",
				Value:   "产品名称",
				Example: "智能手机",
			},
		}

		err := variables.Validate()
		assert.NoError(t, err)

		variable := variables.GetByKey(".用户名")
		require.NotNil(t, variable)
		assert.Equal(t, "用户姓名", variable.Value)
	})
}
