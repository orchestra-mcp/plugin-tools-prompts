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

func GetStartupSchema() *structpb.Struct {
	s, _ := structpb.NewStruct(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"project_id": map[string]any{"type": "string", "description": "Project slug (optional, defaults to global)"},
		},
	})
	return s
}

// GetStartup returns all enabled startup prompts in priority order,
// concatenated into a single system message ready for injection.
func GetStartup(store *storage.DataStorage) ToolHandler {
	return func(ctx context.Context, req *pluginv1.ToolRequest) (*pluginv1.ToolResponse, error) {
		projectID := storage.ResolveProject(helpers.GetString(req.Arguments, "project_id"))

		entries, err := store.ListPrompts(ctx, projectID)
		if err != nil {
			return helpers.ErrorResult("storage_error", err.Error()), nil
		}

		type startupPrompt struct {
			id       string
			title    string
			body     string
			priority int64
		}

		var prompts []startupPrompt
		for _, entry := range entries {
			pid := storage.IDFromPath(entry.Path)
			meta, body, _, err := store.ReadPrompt(ctx, projectID, pid)
			if err != nil {
				continue
			}
			m := meta.AsMap()

			enabled, _ := m["enabled"].(bool)
			if !enabled {
				continue
			}

			trigger, _ := m["trigger"].(string)
			if trigger != "startup" && trigger != "" {
				continue
			}

			title, _ := m["title"].(string)
			priority := int64(0)
			if p, ok := m["priority"].(float64); ok {
				priority = int64(p)
			}

			prompts = append(prompts, startupPrompt{
				id:       pid,
				title:    title,
				body:     body,
				priority: priority,
			})
		}

		sort.Slice(prompts, func(i, j int) bool {
			return prompts[i].priority < prompts[j].priority
		})

		if len(prompts) == 0 {
			return helpers.TextResult("No startup prompts configured.\n"), nil
		}

		var b strings.Builder
		fmt.Fprintf(&b, "## Startup Prompts (%d active)\n\n", len(prompts))
		for i, p := range prompts {
			if i > 0 {
				b.WriteString("\n---\n\n")
			}
			fmt.Fprintf(&b, "### %s (%s)\n\n%s\n", p.title, p.id, p.body)
		}

		return helpers.TextResult(b.String()), nil
	}
}
