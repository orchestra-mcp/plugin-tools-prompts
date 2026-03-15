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

func CreatePromptSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title":      map[string]any{"type": "string", "description": "Short title for the startup prompt (e.g., 'Daily Standup', 'Code Review')"},
			"prompt":     map[string]any{"type": "string", "description": "The full prompt text that will be sent to the AI on startup or when triggered"},
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
			"enabled":    map[string]any{"type": "boolean", "description": "Whether this prompt is active (default: true)"},
			"priority":   map[string]any{"type": "integer", "description": "Execution order priority (lower = first, default: 0)"},
			"tags": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "Tags for categorization (e.g., 'onboarding', 'daily', 'context')",
			},
			"trigger": map[string]any{
				"type":        "string",
				"enum":        []any{"startup", "manual", "scheduled"},
				"description": "When to trigger: startup (every session), manual (on demand), scheduled (time-based). Default: startup",
			},
		},
		"required": []any{"title", "prompt"},
	})
	return s
}

func CreatePrompt(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		if err := helpers.ValidateRequired(req.Arguments, "title", "prompt"); err != nil {
			return helpers.ErrorResult("validation_error", err.Error()), nil
		}

		title := helpers.GetString(req.Arguments, "title")
		prompt := helpers.GetString(req.Arguments, "prompt")
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))
		tags := helpers.GetStringSlice(req.Arguments, "tags")
		trigger := helpers.GetString(req.Arguments, "trigger")
		if trigger == "" {
			trigger = "startup"
		}

		enabled := true
		if req.Arguments != nil {
			if _, ok := req.Arguments.Fields["enabled"]; ok {
				enabled = helpers.GetBool(req.Arguments, "enabled")
			}
		}

		priority := int64(0)
		if req.Arguments != nil {
			if _, ok := req.Arguments.Fields["priority"]; ok {
				priority = int64(helpers.GetInt(req.Arguments, "priority"))
			}
		}

		promptID := newPromptID()
		now := helpers.NowISO()

		meta := map[string]any{
			"id":         promptID,
			"title":      title,
			"enabled":    enabled,
			"priority":   priority,
			"trigger":    trigger,
			"created_at": now,
			"updated_at": now,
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

		_, err = store.WritePrompt(ctx, projectID, promptID, metadata, prompt, 0)
		if err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
		}

		var tagStr string
		if len(tags) > 0 {
			tagStr = fmt.Sprintf("\n- **Tags:** %s", strings.Join(tags, ", "))
		}

		md := fmt.Sprintf("Created startup prompt **%s**\n\n- **ID:** %s\n- **Title:** %s\n- **Trigger:** %s\n- **Priority:** %d\n- **Enabled:** %v\n- **Project:** %s%s",
			promptID, promptID, title, trigger, priority, enabled, projectID, tagStr)
		return helpers.TextResult(md), nil
	}
}

func newPromptID() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return "prompt-" + hex.EncodeToString(b)
}
