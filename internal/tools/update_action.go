package tools

import (
	"context"
	"fmt"

	pluginv1 "github.com/orchestra-mcp/gen-go/orchestra/plugin/v1"
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/storage"
	"github.com/orchestra-mcp/sdk-go/helpers"
	"google.golang.org/protobuf/types/known/structpb"
)

func UpdateActionSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"action_id":  map[string]any{"type": "string", "description": "Action ID to update"},
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
			"title":      map[string]any{"type": "string", "description": "New title (optional)"},
			"prompt":     map[string]any{"type": "string", "description": "New prompt text (optional)"},
			"icon":       map[string]any{"type": "string", "description": "New icon (optional)"},
			"shortcut":   map[string]any{"type": "string", "description": "New keyboard shortcut (optional)"},
			"category":   map[string]any{"type": "string", "description": "New category (optional)"},
			"enabled":    map[string]any{"type": "boolean", "description": "Enable or disable (optional)"},
			"confirm":    map[string]any{"type": "boolean", "description": "Require confirmation (optional)"},
			"tags": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "Replace tags (optional)",
			},
		},
		"required": []any{"action_id"},
	})
	return s
}

func UpdateAction(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		if err := helpers.ValidateRequired(req.Arguments, "action_id"); err != nil {
			return helpers.ErrorResult("validation_error", err.Error()), nil
		}

		actionID := helpers.GetString(req.Arguments, "action_id")
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))

		meta, body, version, err := store.ReadAction(ctx, projectID, actionID)
		if err != nil {
			return helpers.ErrorResult("not_found", fmt.Sprintf("action %s not found: %v", actionID, err)), nil
		}

		m := meta.AsMap()

		if req.Arguments != nil {
			for _, key := range []string{"title", "icon", "shortcut", "category"} {
				if v, ok := req.Arguments.Fields[key]; ok {
					m[key] = v.GetStringValue()
				}
			}
			if v, ok := req.Arguments.Fields["enabled"]; ok {
				m["enabled"] = v.GetBoolValue()
			}
			if v, ok := req.Arguments.Fields["confirm"]; ok {
				m["confirm"] = v.GetBoolValue()
			}
			if v, ok := req.Arguments.Fields["tags"]; ok {
				var tags []any
				for _, t := range v.GetListValue().GetValues() {
					tags = append(tags, t.GetStringValue())
				}
				m["tags"] = tags
			}
			if v, ok := req.Arguments.Fields["prompt"]; ok {
				body = v.GetStringValue()
			}
		}

		m["updated_at"] = helpers.NowISO()

		metadata, err := structpb.NewStruct(m)
		if err != nil {
			return helpers.ErrorResult("internal_error", fmt.Sprintf("build metadata: %v", err)), nil
		}

		_, err = store.WriteAction(ctx, projectID, actionID, metadata, body, version)
		if err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
		}

		return helpers.TextResult(fmt.Sprintf("Updated quick action **%s** in project **%s**.", actionID, projectID)), nil
	}
}
