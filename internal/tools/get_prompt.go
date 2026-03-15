package tools

import (
	"context"
	"fmt"
	"strings"

	pluginv1 "github.com/orchestra-mcp/gen-go/orchestra/plugin/v1"
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/storage"
	"github.com/orchestra-mcp/sdk-go/helpers"
	"google.golang.org/protobuf/types/known/structpb"
)

func GetPromptSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"prompt_id":  map[string]any{"type": "string", "description": "Prompt ID (e.g., prompt-a1b2c3)"},
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
		},
		"required": []any{"prompt_id"},
	})
	return s
}

func GetPrompt(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		if err := helpers.ValidateRequired(req.Arguments, "prompt_id"); err != nil {
			return helpers.ErrorResult("validation_error", err.Error()), nil
		}

		promptID := helpers.GetString(req.Arguments, "prompt_id")
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))

		meta, body, _, err := store.ReadPrompt(ctx, projectID, promptID)
		if err != nil {
			return helpers.ErrorResult("not_found", fmt.Sprintf("prompt %s not found: %v", promptID, err)), nil
		}

		m := meta.AsMap()
		title, _ := m["title"].(string)
		enabled, _ := m["enabled"].(bool)
		trigger, _ := m["trigger"].(string)
		priority := int64(0)
		if p, ok := m["priority"].(float64); ok {
			priority = int64(p)
		}
		createdAt, _ := m["created_at"].(string)

		var tags []string
		if tagList, ok := m["tags"].([]any); ok {
			for _, t := range tagList {
				if s, ok := t.(string); ok {
					tags = append(tags, s)
				}
			}
		}

		var tagStr string
		if len(tags) > 0 {
			tagStr = fmt.Sprintf("\n- **Tags:** %s", strings.Join(tags, ", "))
		}

		md := fmt.Sprintf("## Startup Prompt: %s\n\n- **ID:** %s\n- **Title:** %s\n- **Trigger:** %s\n- **Priority:** %d\n- **Enabled:** %v\n- **Created:** %s\n- **Project:** %s%s\n\n### Prompt Content\n\n%s",
			promptID, promptID, title, trigger, priority, enabled, createdAt, projectID, tagStr, body)
		return helpers.TextResult(md), nil
	}
}
