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

func GetActionSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"action_id":  map[string]any{"type": "string", "description": "Action ID (e.g., action-a1b2c3)"},
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
		},
		"required": []any{"action_id"},
	})
	return s
}

func GetAction(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		if err := helpers.ValidateRequired(req.Arguments, "action_id"); err != nil {
			return helpers.ErrorResult("validation_error", err.Error()), nil
		}

		actionID := helpers.GetString(req.Arguments, "action_id")
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))

		meta, body, _, err := store.ReadAction(ctx, projectID, actionID)
		if err != nil {
			return helpers.ErrorResult("not_found", fmt.Sprintf("action %s not found: %v", actionID, err)), nil
		}

		m := meta.AsMap()
		title, _ := m["title"].(string)
		enabled, _ := m["enabled"].(bool)
		confirm, _ := m["confirm"].(bool)
		icon, _ := m["icon"].(string)
		shortcut, _ := m["shortcut"].(string)
		category, _ := m["category"].(string)
		createdAt, _ := m["created_at"].(string)

		var tags []string
		if tagList, ok := m["tags"].([]any); ok {
			for _, t := range tagList {
				if s, ok := t.(string); ok {
					tags = append(tags, s)
				}
			}
		}

		var extras strings.Builder
		if icon != "" {
			fmt.Fprintf(&extras, "\n- **Icon:** %s", icon)
		}
		if shortcut != "" {
			fmt.Fprintf(&extras, "\n- **Shortcut:** %s", shortcut)
		}
		if category != "" {
			fmt.Fprintf(&extras, "\n- **Category:** %s", category)
		}
		if len(tags) > 0 {
			fmt.Fprintf(&extras, "\n- **Tags:** %s", strings.Join(tags, ", "))
		}

		md := fmt.Sprintf("## Quick Action: %s\n\n- **ID:** %s\n- **Title:** %s\n- **Enabled:** %v\n- **Confirm:** %v\n- **Created:** %s\n- **Project:** %s%s\n\n### Action Prompt\n\n%s",
			actionID, actionID, title, enabled, confirm, createdAt, projectID, extras.String(), body)
		return helpers.TextResult(md), nil
	}
}
