package tools

import (
	"context"
	"fmt"

	pluginv1 "github.com/orchestra-mcp/gen-go/orchestra/plugin/v1"
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/storage"
	"github.com/orchestra-mcp/sdk-go/helpers"
	"google.golang.org/protobuf/types/known/structpb"
)

func UpdatePromptSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"prompt_id":  map[string]any{"type": "string", "description": "Prompt ID to update"},
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
			"title":      map[string]any{"type": "string", "description": "New title (optional)"},
			"prompt":     map[string]any{"type": "string", "description": "New prompt text (optional)"},
			"enabled":    map[string]any{"type": "boolean", "description": "Enable or disable (optional)"},
			"priority":   map[string]any{"type": "integer", "description": "New priority (optional)"},
			"trigger": map[string]any{
				"type":        "string",
				"enum":        []any{"startup", "manual", "scheduled"},
				"description": "New trigger type (optional)",
			},
			"tags": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "Replace tags (optional)",
			},
		},
		"required": []any{"prompt_id"},
	})
	return s
}

func UpdatePrompt(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		if err := helpers.ValidateRequired(req.Arguments, "prompt_id"); err != nil {
			return helpers.ErrorResult("validation_error", err.Error()), nil
		}

		promptID := helpers.GetString(req.Arguments, "prompt_id")
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))

		meta, body, version, err := store.ReadPrompt(ctx, projectID, promptID)
		if err != nil {
			return helpers.ErrorResult("not_found", fmt.Sprintf("prompt %s not found: %v", promptID, err)), nil
		}

		m := meta.AsMap()

		if req.Arguments != nil {
			if v, ok := req.Arguments.Fields["title"]; ok {
				m["title"] = v.GetStringValue()
			}
			if v, ok := req.Arguments.Fields["enabled"]; ok {
				m["enabled"] = v.GetBoolValue()
			}
			if v, ok := req.Arguments.Fields["priority"]; ok {
				m["priority"] = v.GetNumberValue()
			}
			if v, ok := req.Arguments.Fields["trigger"]; ok {
				m["trigger"] = v.GetStringValue()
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

		_, err = store.WritePrompt(ctx, projectID, promptID, metadata, body, version)
		if err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
		}

		return helpers.TextResult(fmt.Sprintf("Updated startup prompt **%s** in project **%s**.", promptID, projectID)), nil
	}
}
