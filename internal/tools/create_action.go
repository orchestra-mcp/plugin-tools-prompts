package tools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	pluginv1 "github.com/orchestra-mcp/gen-go/orchestra/plugin/v1"
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/storage"
	"github.com/orchestra-mcp/sdk-go/helpers"
	"google.golang.org/protobuf/types/known/structpb"
)

func CreateActionSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title":       map[string]any{"type": "string", "description": "Short label for the quick action (e.g., 'Run Tests', 'Deploy Staging')"},
			"prompt":      map[string]any{"type": "string", "description": "The prompt text to execute when this action is triggered"},
			"project_id":  map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
			"icon":        map[string]any{"type": "string", "description": "Icon name for UI display (e.g., 'play', 'rocket', 'bug')"},
			"shortcut":    map[string]any{"type": "string", "description": "Keyboard shortcut hint (e.g., 'Cmd+Shift+T')"},
			"category":    map[string]any{"type": "string", "description": "Category for grouping (e.g., 'development', 'deployment', 'review')"},
			"enabled":     map[string]any{"type": "boolean", "description": "Whether this action is active (default: true)"},
			"confirm":     map[string]any{"type": "boolean", "description": "Require confirmation before executing (default: false)"},
			"tags": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "Tags for filtering and search",
			},
		},
		"required": []any{"title", "prompt"},
	})
	return s
}

func CreateAction(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		if err := helpers.ValidateRequired(req.Arguments, "title", "prompt"); err != nil {
			return helpers.ErrorResult("validation_error", err.Error()), nil
		}

		title := helpers.GetString(req.Arguments, "title")
		prompt := helpers.GetString(req.Arguments, "prompt")
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))
		icon := helpers.GetString(req.Arguments, "icon")
		shortcut := helpers.GetString(req.Arguments, "shortcut")
		category := helpers.GetString(req.Arguments, "category")
		tags := helpers.GetStringSlice(req.Arguments, "tags")

		enabled := true
		if req.Arguments != nil {
			if _, ok := req.Arguments.Fields["enabled"]; ok {
				enabled = helpers.GetBool(req.Arguments, "enabled")
			}
		}

		confirm := false
		if req.Arguments != nil {
			if _, ok := req.Arguments.Fields["confirm"]; ok {
				confirm = helpers.GetBool(req.Arguments, "confirm")
			}
		}

		actionID := newActionID()
		now := helpers.NowISO()

		meta := map[string]any{
			"id":         actionID,
			"title":      title,
			"enabled":    enabled,
			"confirm":    confirm,
			"created_at": now,
			"updated_at": now,
		}
		if icon != "" {
			meta["icon"] = icon
		}
		if shortcut != "" {
			meta["shortcut"] = shortcut
		}
		if category != "" {
			meta["category"] = category
		}
		if len(tags) > 0 {
			tagValues := make([]any, len(tags))
			for i, t := range tags {
				tagValues[i] = t
			}
			meta["tags"] = tagValues
		}

		metadata, err := structpb.NewStruct(meta)
		if err != nil {
			return helpers.ErrorResult("internal_error", fmt.Sprintf("build metadata: %v", err)), nil
		}

		_, err = store.WriteAction(ctx, projectID, actionID, metadata, prompt, 0)
		if err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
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

		md := fmt.Sprintf("Created quick action **%s**\n\n- **ID:** %s\n- **Title:** %s\n- **Enabled:** %v\n- **Confirm:** %v\n- **Project:** %s%s",
			actionID, actionID, title, enabled, confirm, projectID, extras.String())
		return helpers.TextResult(md), nil
	}
}

func newActionID() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return "action-" + hex.EncodeToString(b)
}
