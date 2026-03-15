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

func ListActionsSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
			"category":   map[string]any{"type": "string", "description": "Filter by category (optional)"},
			"enabled":    map[string]any{"type": "boolean", "description": "Filter by enabled status (optional)"},
			"tag":        map[string]any{"type": "string", "description": "Filter by tag (optional)"},
		},
	})
	return s
}

func ListActions(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))
		categoryFilter := helpers.GetString(req.Arguments, "category")
		tagFilter := helpers.GetString(req.Arguments, "tag")

		var enabledFilter *bool
		if req.Arguments != nil {
			if _, ok := req.Arguments.Fields["enabled"]; ok {
				v := helpers.GetBool(req.Arguments, "enabled")
				enabledFilter = &v
			}
		}

		entries, err := store.ListActions(ctx, projectID)
		if err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
		}

		type actionInfo struct {
			id       string
			title    string
			icon     string
			shortcut string
			category string
			enabled  bool
			tags     []string
		}

		var actions []actionInfo
		for _, entry := range entries {
			aid := storage.IDFromPath(entry.Path)
			meta, _, _, err := store.ReadAction(ctx, projectID, aid)
			if err != nil {
				continue
			}
			m := meta.AsMap()

			title, _ := m["title"].(string)
			icon, _ := m["icon"].(string)
			shortcut, _ := m["shortcut"].(string)
			category, _ := m["category"].(string)
			enabled, _ := m["enabled"].(bool)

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
			if categoryFilter != "" && category != categoryFilter {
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

			actions = append(actions, actionInfo{
				id:       aid,
				title:    title,
				icon:     icon,
				shortcut: shortcut,
				category: category,
				enabled:  enabled,
				tags:     tags,
			})
		}

		if len(actions) == 0 {
			return helpers.TextResult(fmt.Sprintf("## Quick Actions (%s)\n\nNo actions found.\n", projectID)), nil
		}

		var b strings.Builder
		fmt.Fprintf(&b, "## Quick Actions (%s) — %d found\n\n", projectID, len(actions))
		fmt.Fprintf(&b, "| ID | Title | Icon | Shortcut | Category | Enabled | Tags |\n")
		fmt.Fprintf(&b, "|----|-------|------|----------|----------|---------|------|\n")
		for _, a := range actions {
			enabledStr := "yes"
			if !a.enabled {
				enabledStr = "no"
			}
			iconStr := "—"
			if a.icon != "" {
				iconStr = a.icon
			}
			shortcutStr := "—"
			if a.shortcut != "" {
				shortcutStr = a.shortcut
			}
			catStr := "—"
			if a.category != "" {
				catStr = a.category
			}
			tagStr := "—"
			if len(a.tags) > 0 {
				tagStr = strings.Join(a.tags, ", ")
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n",
				a.id, a.title, iconStr, shortcutStr, catStr, enabledStr, tagStr)
		}

		return helpers.TextResult(b.String()), nil
	}
}
