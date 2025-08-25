package main

import (
	"encoding/json"
	"fmt"
	"log"

	"multi-message-system/internal/model"
)

func main() {
	// 示例1: 创建模板变量
	variables := model.TemplateVariables{
		{
			Key:     ".order_id",
			Value:   "订单id",
			Example: "ORD20241212001",
		},
		{
			Key:     ".amount",
			Value:   "总数",
			Example: "¥99.00",
		},
		{
			Key:     ".delivery_time",
			Value:   "时间",
			Example: "2024-12-12 10:30:00",
		},
	}

	// 示例2: 验证变量
	if err := variables.Validate(); err != nil {
		log.Fatalf("Variables validation failed: %v", err)
	}
	fmt.Println("✅ Variables validation passed")

	// 示例3: 转换为JSON
	jsonData, err := json.MarshalIndent(variables, "", "  ")
	if err != nil {
		log.Fatalf("JSON marshal failed: %v", err)
	}
	fmt.Println("📄 Variables JSON:")
	fmt.Println(string(jsonData))

	// 示例4: 创建模板
	template := &model.Template{
		Name:      "订单确认通知",
		Type:      model.ChannelTypeEmail,
		Subject:   "订单确认 - {{.order_id}}",
		Content:   "您的订单 {{.order_id}} 已确认，金额 {{.amount}}，预计送达时间 {{.delivery_time}}",
		Variables: variables,
		Category:  "order",
		Status:    model.TemplateStatusActive,
	}

	// 示例5: 获取变量映射
	variableMap := template.GetVariables().ToMap()
	fmt.Println("\n🗂️ Variable Map:")
	for key, value := range variableMap {
		fmt.Printf("  %s: %v\n", key, value)
	}

	// 示例6: 获取详细变量映射
	detailMap := template.GetVariables().ToDetailMap()
	fmt.Println("\n📋 Detailed Variable Map:")
	detailJSON, _ := json.MarshalIndent(detailMap, "", "  ")
	fmt.Println(string(detailJSON))

	// 示例7: 根据键名查找变量
	orderIdVar := template.GetVariableByKey(".order_id")
	if orderIdVar != nil {
		fmt.Printf("\n🔍 Found variable: %s = %s (example: %s)\n", 
			orderIdVar.Key, orderIdVar.Value, orderIdVar.Example)
	}

	// 示例8: 获取所有变量键名
	keys := template.GetVariables().Keys()
	fmt.Printf("\n🔑 All variable keys: %v\n", keys)

	// 示例9: 创建模板请求
	templateRequest := &model.TemplateRequest{
		Name:      "新订单通知",
		Type:      model.ChannelTypeSMS,
		Content:   "您有新订单{{.order_id}}，金额{{.amount}}",
		Variables: variables,
		Status:    model.TemplateStatusDraft,
		Category:  "notification",
	}

	fmt.Println("\n📝 Template Request created successfully")
	requestJSON, _ := json.MarshalIndent(templateRequest, "", "  ")
	fmt.Println(string(requestJSON))

	// 示例10: 演示错误处理
	fmt.Println("\n❌ Testing validation errors:")
	
	// 空键名
	invalidVariables1 := model.TemplateVariables{
		{Key: "", Value: "测试", Example: "test"},
	}
	if err := invalidVariables1.Validate(); err != nil {
		fmt.Printf("  Empty key error: %v\n", err)
	}

	// 重复键名
	invalidVariables2 := model.TemplateVariables{
		{Key: ".test", Value: "测试1", Example: "test1"},
		{Key: ".test", Value: "测试2", Example: "test2"},
	}
	if err := invalidVariables2.Validate(); err != nil {
		fmt.Printf("  Duplicate key error: %v\n", err)
	}

	// 空值
	invalidVariables3 := model.TemplateVariables{
		{Key: ".test", Value: "", Example: "test"},
	}
	if err := invalidVariables3.Validate(); err != nil {
		fmt.Printf("  Empty value error: %v\n", err)
	}

	fmt.Println("\n🎉 All examples completed successfully!")
}

// 演示如何在数据库操作中使用新的变量格式
func demonstrateDatabaseUsage() {
	// 这个函数展示如何在实际的数据库操作中使用新的变量格式
	
	// 创建模板变量
	variables := model.TemplateVariables{
		{
			Key:     ".user_name",
			Value:   "用户名",
			Example: "张三",
		},
		{
			Key:     ".verification_code",
			Value:   "验证码",
			Example: "123456",
		},
		{
			Key:     ".expire_time",
			Value:   "过期时间",
			Example: "5分钟",
		},
	}

	// 创建模板
	template := &model.Template{
		Name:      "验证码通知",
		Type:      model.ChannelTypeSMS,
		Content:   "【系统通知】{{.user_name}}，您的验证码是{{.verification_code}}，{{.expire_time}}内有效。",
		Variables: variables,
		Category:  "auth",
		Status:    model.TemplateStatusActive,
	}

	// 在实际使用中，你可以这样保存到数据库：
	// db.Create(template)

	// 从数据库查询时，Variables字段会自动反序列化为TemplateVariables类型
	// var retrievedTemplate model.Template
	// db.First(&retrievedTemplate, template.ID)

	fmt.Println("📊 Database usage example:")
	fmt.Printf("Template: %s\n", template.Name)
	fmt.Printf("Variables count: %d\n", len(template.Variables))
	
	// 使用变量进行模板渲染
	renderData := template.GetVariables().ToMap()
	fmt.Printf("Render data: %+v\n", renderData)
}

// 演示如何处理API请求中的变量数据
func demonstrateAPIUsage() {
	// 模拟从API接收到的JSON数据
	jsonData := `{
		"name": "支付成功通知",
		"type": "email",
		"subject": "支付成功 - 订单{{.order_id}}",
		"content": "尊敬的{{.customer_name}}，您的订单{{.order_id}}支付成功，金额{{.amount}}。",
		"variables": [
			{
				"key": ".customer_name",
				"value": "客户姓名",
				"example": "李四"
			},
			{
				"key": ".order_id",
				"value": "订单号",
				"example": "ORD20241212002"
			},
			{
				"key": ".amount",
				"value": "支付金额",
				"example": "¥199.00"
			}
		],
		"category": "payment",
		"status": "active"
	}`

	// 解析JSON到TemplateRequest
	var request model.TemplateRequest
	if err := json.Unmarshal([]byte(jsonData), &request); err != nil {
		log.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	fmt.Println("🌐 API usage example:")
	fmt.Printf("Template name: %s\n", request.Name)
	fmt.Printf("Variables count: %d\n", len(request.Variables))
	
	// 验证变量
	if err := request.Variables.Validate(); err != nil {
		fmt.Printf("Validation error: %v\n", err)
		return
	}

	// 转换为模板对象
	template := &model.Template{
		Name:      request.Name,
		Type:      request.Type,
		Subject:   request.Subject,
		Content:   request.Content,
		Variables: request.Variables,
		Category:  request.Category,
		Status:    request.Status,
	}

	fmt.Printf("✅ Template created from API request: %s\n", template.Name)
}

// 演示变量的高级用法
func demonstrateAdvancedUsage() {
	fmt.Println("\n🚀 Advanced usage examples:")

	// 创建复杂的变量集合
	variables := model.TemplateVariables{
		{Key: ".company_name", Value: "公司名称", Example: "科技有限公司"},
		{Key: ".product_name", Value: "产品名称", Example: "智能手机"},
		{Key: ".price", Value: "价格", Example: "¥2999.00"},
		{Key: ".discount", Value: "折扣", Example: "8.5折"},
		{Key: ".final_price", Value: "最终价格", Example: "¥2549.15"},
		{Key: ".promotion_end", Value: "促销结束时间", Example: "2024-12-31 23:59:59"},
	}

	// 1. 批量操作
	fmt.Printf("1. 总共有 %d 个变量\n", len(variables))
	fmt.Printf("2. 变量键名: %v\n", variables.Keys())

	// 2. 条件查找
	priceVar := variables.GetByKey(".price")
	if priceVar != nil {
		fmt.Printf("3. 价格变量: %s (%s)\n", priceVar.Value, priceVar.Example)
	}

	// 3. 生成不同格式的数据
	simpleMap := variables.ToMap()
	detailMap := variables.ToDetailMap()
	
	fmt.Printf("4. 简单映射包含 %d 个键\n", len(simpleMap))
	fmt.Printf("5. 详细映射包含 %d 个键\n", len(detailMap))

	// 4. 模板内容示例
	templateContent := `
尊敬的客户，

{{.company_name}}为您推荐{{.product_name}}，
原价{{.price}}，现在{{.discount}}，
最终价格仅需{{.final_price}}！

促销活动截止到{{.promotion_end}}，机会难得，不要错过！

感谢您的支持！
`

	fmt.Printf("6. 模板内容示例:\n%s\n", templateContent)
}
