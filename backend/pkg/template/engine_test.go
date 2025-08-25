package template

import (
	"testing"

	"multi-message-system/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEngine_RenderTemplate_WithLeadingDotVariables(t *testing.T) {
	engine := NewEngine()

	tmpl := &model.Template{
		Name:    "Test Template",
		Type:    model.ChannelTypeEmail,
		Subject: "Hello {{.name}}",
		Content: "Your order ID is {{.order_id}}.",
		Status:  model.TemplateStatusActive,
		Variables: model.TemplateVariables{
			{
				Key:     ".name", // Variable from template definition
				Value:   "Default Name",
				Example: "John Doe",
			},
		},
	}

	// Input variables will override template defaults
	inputVars := map[string]interface{}{
		".name":      "Alice", // Input variable with leading dot
		".order_id": "ORD12345",
	}

	result, err := engine.RenderTemplate(tmpl, inputVars)

	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "Hello Alice", result.Subject)
	assert.Equal(t, "Your order ID is ORD12345.", result.Content)

	// Check that the final variables map has keys without the leading dot
	assert.Equal(t, "Alice", result.Variables["name"])
	assert.Equal(t, "ORD12345", result.Variables["order_id"])
	assert.NotContains(t, result.Variables, ".name", "The final map should not contain keys with leading dots")
	assert.NotContains(t, result.Variables, ".order_id", "The final map should not contain keys with leading dots")
}

