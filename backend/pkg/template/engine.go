package template

import (
	"bytes"
	"fmt"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
	"time"

	"multi-message-system/internal/model"
)

// Engine 模板引擎
type Engine struct {
	funcMap texttemplate.FuncMap
}

// NewEngine 创建模板引擎
func NewEngine() *Engine {
	return &Engine{
		funcMap: createFuncMap(),
	}
}

// RenderTemplate 渲染模板
func (e *Engine) RenderTemplate(tmpl *model.Template, variables map[string]interface{}) (*RenderResult, error) {
	if tmpl == nil {
		return nil, fmt.Errorf("template is nil")
	}

	if !tmpl.IsActive() {
		return nil, fmt.Errorf("template %s is not active", tmpl.Name)
	}

	// 合并模板变量和传入变量
	data := e.mergeVariables(tmpl.GetVariables().ToMap(), variables)

	// 渲染主题
	subject, err := e.renderText(tmpl.Subject, data)
	if err != nil {
		return nil, fmt.Errorf("failed to render subject: %w", err)
	}

	// 渲染内容
	var content string
	switch tmpl.Type {
	case model.ChannelTypeEmail:
		// 邮件可能包含HTML
		settings := tmpl.GetSettings()
		if contentType, ok := settings["content_type"].(string); ok && contentType == "html" {
			content, err = e.renderHTML(tmpl.Content, data)
		} else {
			content, err = e.renderText(tmpl.Content, data)
		}
	default:
		// 其他渠道使用文本渲染
		content, err = e.renderText(tmpl.Content, data)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to render content: %w", err)
	}

	result := &RenderResult{
		TemplateID:   tmpl.ID,
		TemplateName: tmpl.Name,
		Subject:      subject,
		Content:      content,
		Variables:    data,
		RenderedAt:   time.Now(),
	}

	return result, nil
}

// renderText 渲染文本模板
func (e *Engine) renderText(templateStr string, data map[string]interface{}) (string, error) {
	if templateStr == "" {
		return "", nil
	}

	tmpl, err := texttemplate.New("template").Funcs(e.funcMap).Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse text template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute text template: %w", err)
	}

	return buf.String(), nil
}

// renderHTML 渲染HTML模板
func (e *Engine) renderHTML(templateStr string, data map[string]interface{}) (string, error) {
	if templateStr == "" {
		return "", nil
	}

	tmpl, err := htmltemplate.New("template").Funcs(e.funcMap).Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute HTML template: %w", err)
	}

	return buf.String(), nil
}

// ValidateTemplate 验证模板语法
func (e *Engine) ValidateTemplate(templateStr string, isHTML bool) error {
	if templateStr == "" {
		return nil
	}

	if isHTML {
		_, err := htmltemplate.New("validation").Funcs(e.funcMap).Parse(templateStr)
		return err
	} else {
		_, err := texttemplate.New("validation").Funcs(e.funcMap).Parse(templateStr)
		return err
	}
}

// PreviewTemplate 预览模板
func (e *Engine) PreviewTemplate(subject, content string, variables map[string]interface{}, isHTML bool) (*PreviewResult, error) {
	// 渲染主题
	renderedSubject, err := e.renderText(subject, variables)
	if err != nil {
		return nil, fmt.Errorf("failed to render subject: %w", err)
	}

	// 渲染内容
	var renderedContent string
	if isHTML {
		renderedContent, err = e.renderHTML(content, variables)
	} else {
		renderedContent, err = e.renderText(content, variables)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to render content: %w", err)
	}

	return &PreviewResult{
		Subject:   renderedSubject,
		Content:   renderedContent,
		Variables: variables,
		IsHTML:    isHTML,
	}, nil
}

// ExtractVariables 从模板中提取变量
func (e *Engine) ExtractVariables(templateStr string) ([]string, error) {
	if templateStr == "" {
		return nil, nil
	}

	// 使用正则表达式提取变量
	// 这里简化实现，实际可能需要更复杂的解析
	var variables []string

	// 查找 {{.variable}} 格式的变量
	start := 0
	for {
		startIdx := strings.Index(templateStr[start:], "{{.")
		if startIdx == -1 {
			break
		}
		startIdx += start

		endIdx := strings.Index(templateStr[startIdx:], "}}")
		if endIdx == -1 {
			break
		}
		endIdx += startIdx

		// 提取变量名
		varExpr := templateStr[startIdx+3 : endIdx]
		varName := strings.TrimSpace(strings.Split(varExpr, " ")[0])

		// 避免重复
		found := false
		for _, v := range variables {
			if v == varName {
				found = true
				break
			}
		}
		if !found {
			variables = append(variables, varName)
		}

		start = endIdx + 2
	}

	return variables, nil
}

// mergeVariables 合并变量，并处理键名
func (e *Engine) mergeVariables(templateVars, inputVars map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// processAndSet a helper function to trim leading dots from keys
	processAndSet := func(vars map[string]interface{}) {
		for k, v := range vars {
			// 移除变量名前的点，以兼容Go模板语法
			newKey := strings.TrimPrefix(k, ".")
			result[newKey] = v
		}
	}

	// 先添加模板默认变量
	processAndSet(templateVars)

	// 再添加输入变量（会覆盖默认值）
	processAndSet(inputVars)

	// 添加系统变量
	result["now"] = time.Now()
	result["today"] = time.Now().Format("2006-01-02")
	result["timestamp"] = time.Now().Unix()

	return result
}

// createFuncMap 创建模板函数映射
func createFuncMap() texttemplate.FuncMap {
	return texttemplate.FuncMap{
		// 字符串函数
		"upper":     strings.ToUpper,
		"lower":     strings.ToLower,
		"title":     strings.Title,
		"trim":      strings.TrimSpace,
		"replace":   strings.ReplaceAll,
		"contains":  strings.Contains,
		"hasPrefix": strings.HasPrefix,
		"hasSuffix": strings.HasSuffix,

		// 时间函数
		"formatTime": func(t time.Time, layout string) string {
			return t.Format(layout)
		},
		"now": time.Now,
		"addDays": func(days int) time.Time {
			return time.Now().AddDate(0, 0, days)
		},
		"addHours": func(hours int) time.Time {
			return time.Now().Add(time.Duration(hours) * time.Hour)
		},

		// 数学函数
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"mul": func(a, b int) int { return a * b },
		"div": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a / b
		},

		// 条件函数
		"default": func(defaultVal, val interface{}) interface{} {
			if val == nil || val == "" {
				return defaultVal
			}
			return val
		},
		"empty": func(val interface{}) bool {
			return val == nil || val == ""
		},

		// 格式化函数
		"printf": fmt.Sprintf,
		"json": func(v interface{}) string {
			// 简化的JSON序列化
			return fmt.Sprintf("%+v", v)
		},

		// HTML函数（仅用于HTML模板）
		"safeHTML": func(s string) htmltemplate.HTML {
			return htmltemplate.HTML(s)
		},
		"safeCSS": func(s string) htmltemplate.CSS {
			return htmltemplate.CSS(s)
		},
		"safeJS": func(s string) htmltemplate.JS {
			return htmltemplate.JS(s)
		},
	}
}

// RenderResult 渲染结果
type RenderResult struct {
	TemplateID   uint                   `json:"template_id"`
	TemplateName string                 `json:"template_name"`
	Subject      string                 `json:"subject"`
	Content      string                 `json:"content"`
	Variables    map[string]interface{} `json:"variables"`
	RenderedAt   time.Time              `json:"rendered_at"`
}

// PreviewResult 预览结果
type PreviewResult struct {
	Subject   string                 `json:"subject"`
	Content   string                 `json:"content"`
	Variables map[string]interface{} `json:"variables"`
	IsHTML    bool                   `json:"is_html"`
}

// TemplateError 模板错误
type TemplateError struct {
	TemplateID   uint   `json:"template_id"`
	TemplateName string `json:"template_name"`
	Type         string `json:"type"`
	Message      string `json:"message"`
	Line         int    `json:"line,omitempty"`
	Column       int    `json:"column,omitempty"`
}

// Error 实现error接口
func (e *TemplateError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("template %s (%d) %s error at line %d: %s",
			e.TemplateName, e.TemplateID, e.Type, e.Line, e.Message)
	}
	return fmt.Sprintf("template %s (%d) %s error: %s",
		e.TemplateName, e.TemplateID, e.Type, e.Message)
}

// NewTemplateError 创建模板错误
func NewTemplateError(templateID uint, templateName, errorType, message string) *TemplateError {
	return &TemplateError{
		TemplateID:   templateID,
		TemplateName: templateName,
		Type:         errorType,
		Message:      message,
	}
}
