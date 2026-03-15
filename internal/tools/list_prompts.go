package tools

import (
	"context"
	"fmt"
	"sort"
	"strings"

	pluginv1 "github.com/orchestra-mcp/gen-go/orchestra/plugin/v1"
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/storage"
	"github.com/orchestra-mcp/sdk-go/helpers"
	"google.golang.org/protobuf/types/known/structpb"
)

func ListPromptsSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
			"trigger":    map[string]any{"type": "string", "description": "Filter by trigger type: startup, manual, scheduled (optional)"},
			"enabled":    map[string]any{"type": "boolean", "description": "Filter by enabled status (optional)"},
			"tag":        map[string]any{"type": "string", "description": "Filter by tag (optional)"},
		},
	})
	return s
}

func ListPrompts(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))
		triggerFilter := helpers.GetString(req.Arguments, "trigger")
		tagFilter := helpers.GetString(req.Arguments, "tag")

		var enabledFilter *bool
		if req.Arguments != nil {
			if _, ok := req.Arguments.Fields["enabled"]; ok {
				v := helpers.GetBool(req.Arguments, "enabled")
				enabledFilter = &v
			}
		}

		entries, err := store.ListPrompts(ctx, projectID)
		if err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
		}

		type promptInfo struct {
			id       string
			title    string
			trigger  string
			enabled  bool
			priority int64
			tags     []string
		}

		var prompts []promptInfo
		for _, entry := range entries {
			pid := storage.IDFromPath(entry.Path)
			meta, _, _, err := store.ReadPrompt(ctx, projectID, pid)
			if err != nil {
				continue
			}
			m := meta.AsMap()

			title, _ := m["title"].(string)
			trigger, _ := m["trigger"].(string)
			enabled, _ := m["enabled"].(bool)
			priority := int64(0)
			if p, ok := m["priority"].(float64); ok {
				priority = int64(p)
			}

			var tags []string
			if tagList, ok := m["tags"].([]any); ok {
				for _, t := range tagList {
					if s, ok := t.(string); ok {
						tags = append(tags, s)
					}
				}
			}

			if enabledFilter != nil && enabled != *enabledFilter {
				continue
			}
			if triggerFilter != "" && trigger != triggerFilter {
				continue
			}
			if tagFilter != "" {
				found := false
				for _, t := range tags {
					if t == tagFilter {
						found = true
						break
					}
				}
				if !found {
					continue
				}
			}

			prompts = append(prompts, promptInfo{
				id:       pid,
				title:    title,
				trigger:  trigger,
				enabled:  enabled,
				priority: priority,
				tags:     tags,
			})
		}

		sort.Slice(prompts, func(i, j int) bool {
			return prompts[i].priority < prompts[j].priority
		})

		if len(prompts) == 0 {
			return helpers.TextResult(fmt.Sprintf("## Startup Prompts (%s)\n\nNo prompts found.\n", projectID)), nil
		}

		var b strings.Builder
		fmt.Fprintf(&b, "## Startup Prompts (%s) — %d found\n\n", projectID, len(prompts))
		fmt.Fprintf(&b, "| ID | Title | Trigger | Priority | Enabled | Tags |\n")
		fmt.Fprintf(&b, "|----|-------|---------|----------|---------|------|\n")
		for _, p := range prompts {
			enabledStr := "yes"
			if !p.enabled {
				enabledStr = "no"
			}
			tagStr := "—"
			if len(p.tags) > 0 {
				tagStr = strings.Join(p.tags, ", ")
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %d | %s | %s |\n",
				p.id, p.title, p.trigger, p.priority, enabledStr, tagStr)
		}

		return helpers.TextResult(b.String()), nil
	}
}
