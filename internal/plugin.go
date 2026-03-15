package internal

import (
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/storage"
	"github.com/orchestra-mcp/plugin-tools-prompts/internal/tools"
	"github.com/orchestra-mcp/sdk-go/plugin"
)

// ToolsPlugin holds the storage reference and registers all tools.
type ToolsPlugin struct {
	Storage *storage.DataStorage
}

// RegisterTools registers all 11 prompt and quick action tools with the plugin builder.
func (tp *ToolsPlugin) RegisterTools(builder *plugin.PluginBuilder) {
	s := tp.Storage

	// Startup prompts (5 tools)
	builder.RegisterTool("create_prompt",
		"Create a startup prompt that runs automatically on session start or on demand",
		tools.CreatePromptSchema(), tools.CreatePrompt(s))

	builder.RegisterTool("get_prompt",
		"Get a startup prompt by ID with its full content",
		tools.GetPromptSchema(), tools.GetPrompt(s))

	builder.RegisterTool("update_prompt",
		"Update a startup prompt's title, content, trigger, priority, or enabled status",
		tools.UpdatePromptSchema(), tools.UpdatePrompt(s))

	builder.RegisterTool("delete_prompt",
		"Delete a startup prompt",
		tools.DeletePromptSchema(), tools.DeletePrompt(s))

	builder.RegisterTool("list_prompts",
		"List all startup prompts with optional filtering by trigger type, enabled status, or tag",
		tools.ListPromptsSchema(), tools.ListPrompts(s))

	// Quick actions (5 tools)
	builder.RegisterTool("create_action",
		"Create a quick action — a reusable prompt with optional icon, shortcut, and category for fast access",
		tools.CreateActionSchema(), tools.CreateAction(s))

	builder.RegisterTool("get_action",
		"Get a quick action by ID with its full prompt content",
		tools.GetActionSchema(), tools.GetAction(s))

	builder.RegisterTool("update_action",
		"Update a quick action's title, prompt, icon, shortcut, category, or enabled status",
		tools.UpdateActionSchema(), tools.UpdateAction(s))

	builder.RegisterTool("delete_action",
		"Delete a quick action",
		tools.DeleteActionSchema(), tools.DeleteAction(s))

	builder.RegisterTool("list_actions",
		"List all quick actions with optional filtering by category, enabled status, or tag",
		tools.ListActionsSchema(), tools.ListActions(s))

	// Composite (1 tool)
	builder.RegisterTool("get_startup",
		"Get all enabled startup prompts in priority order, ready for session injection",
		tools.GetStartupSchema(), tools.GetStartup(s))
}
