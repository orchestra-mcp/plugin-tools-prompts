package tools

import (
	"context"
	"fmt"

	pluginv1 "github.com/orchestra-mcp/gen-go/orchestra/plugin/v1"
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/storage"
	"github.com/orchestra-mcp/sdk-go/helpers"
	"google.golang.org/protobuf/types/known/structpb"
)

func DeleteActionSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"action_id":  map[string]any{"type": "string", "description": "Action ID to delete"},
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
		},
		"required": []any{"action_id"},
	})
	return s
}

func DeleteAction(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		if err := helpers.ValidateRequired(req.Arguments, "action_id"); err != nil {
			return helpers.ErrorResult("validation_error", err.Error()), nil
		}

		actionID := helpers.GetString(req.Arguments, "action_id")
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))

		if err := store.DeleteAction(ctx, projectID, actionID); err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
		}

		return helpers.TextResult(fmt.Sprintf("Deleted quick action **%s** from project **%s**.", actionID, projectID)), nil
	}
}
