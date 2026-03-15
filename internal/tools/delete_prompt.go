package tools

import (
	"context"
	"fmt"

	pluginv1 "github.com/orchestra-mcp/gen-go/orchestra/plugin/v1"
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/storage"
	"github.com/orchestra-mcp/sdk-go/helpers"
	"google.golang.org/protobuf/types/known/structpb"
)

func DeletePromptSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"prompt_id":  map[string]any{"type": "string", "description": "Prompt ID to delete"},
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
		},
		"required": []any{"prompt_id"},
	})
	return s
}

func DeletePrompt(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		if err := helpers.ValidateRequired(req.Arguments, "prompt_id"); err != nil {
			return helpers.ErrorResult("validation_error", err.Error()), nil
		}

		promptID := helpers.GetString(req.Arguments, "prompt_id")
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))

		if err := store.DeletePrompt(ctx, projectID, promptID); err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
		}

		return helpers.TextResult(fmt.Sprintf("Deleted startup prompt **%s** from project **%s**.", promptID, projectID)), nil
	}
}
