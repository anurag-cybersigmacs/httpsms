package entities

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// templateVariablePattern matches variables in a template e.g. {{ order_id }}
var templateVariablePattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}`)

// MessageTemplate is reusable message content with variables e.g. "Hi {{name}}, your order {{order_id}} has shipped"
type MessageTemplate struct {
	ID        uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;" example:"32343a19-da5e-4b1b-a767-3298a73703cb"`
	UserID    UserID    `json:"user_id" gorm:"uniqueIndex:idx_message_templates__user_id_name" example:"WB7DRDWrJZRGbYrv2CKGkqbzvqdC"`
	Name      string    `json:"name" gorm:"uniqueIndex:idx_message_templates__user_id_name" example:"order-shipped"`
	Content   string    `json:"content" example:"Hi {{name}}, your order {{order_id}} has shipped."`
	CreatedAt time.Time `json:"created_at" example:"2022-06-05T14:26:02.302718+03:00"`
	UpdatedAt time.Time `json:"updated_at" example:"2022-06-05T14:26:10.303278+03:00"`
}

// MessageTemplateWithVariables is a template together with the names of its variables
type MessageTemplateWithVariables struct {
	MessageTemplate
	Variables []string `json:"variables" example:"name,order_id"`
}

// TemplateVariables returns the unique variable names in a template content, in alphabetical order
func TemplateVariables(content string) []string {
	seen := map[string]bool{}
	var names []string
	for _, match := range templateVariablePattern.FindAllStringSubmatch(content, -1) {
		if !seen[match[1]] {
			seen[match[1]] = true
			names = append(names, match[1])
		}
	}
	sort.Strings(names)
	return names
}

// RenderTemplate replaces the variables in a template content. It returns the names of variables which have no value.
func RenderTemplate(content string, variables map[string]string) (string, []string) {
	var missing []string
	seen := map[string]bool{}
	result := templateVariablePattern.ReplaceAllStringFunc(content, func(match string) string {
		name := templateVariablePattern.FindStringSubmatch(match)[1]
		value, ok := variables[name]
		if !ok {
			if !seen[name] {
				seen[name] = true
				missing = append(missing, name)
			}
			return match
		}
		return value
	})
	sort.Strings(missing)
	return strings.TrimSpace(result), missing
}

// WithVariables returns the template with the names of its variables
func (template *MessageTemplate) WithVariables() *MessageTemplateWithVariables {
	return &MessageTemplateWithVariables{
		MessageTemplate: *template,
		Variables:       append([]string{}, TemplateVariables(template.Content)...),
	}
}
