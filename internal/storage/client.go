package storage

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	pluginv1 "github.com/orchestra-mcp/gen-go/orchestra/plugin/v1"
	"github.com/orchestra-mcp/sdk-go/helpers"
	"google.golang.org/protobuf/types/known/structpb"
)

// PromptsDir is the subdirectory that holds startup prompt files.
const PromptsDir = "prompts"

// ActionsDir is the subdirectory that holds quick action files.
const ActionsDir = "actions"

// GlobalProject is the project slug used for unscoped items.
const GlobalProject = ".global"

// StorageClient sends requests to the orchestrator for storage operations.
type StorageClient interface {
	Send(ctx context.Context, req *pluginv1.PluginRequest) (*pluginv1.PluginResponse, error)
}

// DataStorage wraps the storage client for tool handlers.
type DataStorage struct {
	client StorageClient
}

// NewDataStorage creates a new DataStorage with the given client.
func NewDataStorage(client StorageClient) *DataStorage {
	return &DataStorage{client: client}
}

// ResolveProject returns the project slug to use, defaulting to GlobalProject.
func ResolveProject(projectID string) string {
	if projectID == "" {
		return GlobalProject
	}
	return projectID
}

// ---------- Prompt operations ----------

func promptPath(projectSlug, promptID string) string {
	return filepath.Join(projectSlug, PromptsDir, promptID+".md")
}

// ReadPrompt loads a startup prompt by project and ID.
func (ds *DataStorage) ReadPrompt(ctx context.Context, projectSlug, promptID string) (*structpb.Struct, string, int64, error) {
	path := promptPath(projectSlug, promptID)
	resp, err := ds.storageRead(ctx, path)
	if err != nil {
		return nil, "", 0, fmt.Errorf("read prompt %s/%s: %w", projectSlug, promptID, err)
	}
	return resp.Metadata, string(resp.Content), resp.Version, nil
}

// WritePrompt persists a startup prompt.
func (ds *DataStorage) WritePrompt(ctx context.Context, projectSlug, promptID string, metadata *structpb.Struct, body string, expectedVersion int64) (int64, error) {
	path := promptPath(projectSlug, promptID)
	return ds.storageWrite(ctx, path, metadata, []byte(body), expectedVersion)
}

// DeletePrompt removes a startup prompt.
func (ds *DataStorage) DeletePrompt(ctx context.Context, projectSlug, promptID string) error {
	path := promptPath(projectSlug, promptID)
	return ds.storageDelete(ctx, path)
}

// ListPrompts returns all prompt entries for a project.
func (ds *DataStorage) ListPrompts(ctx context.Context, projectSlug string) ([]*pluginv1.StorageEntry, error) {
	prefix := filepath.Join(projectSlug, PromptsDir) + string(filepath.Separator)
	return ds.storageList(ctx, prefix, "*.md")
}

// ---------- Quick Action operations ----------

func actionPath(projectSlug, actionID string) string {
	return filepath.Join(projectSlug, ActionsDir, actionID+".md")
}

// ReadAction loads a quick action by project and ID.
func (ds *DataStorage) ReadAction(ctx context.Context, projectSlug, actionID string) (*structpb.Struct, string, int64, error) {
	path := actionPath(projectSlug, actionID)
	resp, err := ds.storageRead(ctx, path)
	if err != nil {
		return nil, "", 0, fmt.Errorf("read action %s/%s: %w", projectSlug, actionID, err)
	}
	return resp.Metadata, string(resp.Content), resp.Version, nil
}

// WriteAction persists a quick action.
func (ds *DataStorage) WriteAction(ctx context.Context, projectSlug, actionID string, metadata *structpb.Struct, body string, expectedVersion int64) (int64, error) {
	path := actionPath(projectSlug, actionID)
	return ds.storageWrite(ctx, path, metadata, []byte(body), expectedVersion)
}

// DeleteAction removes a quick action.
func (ds *DataStorage) DeleteAction(ctx context.Context, projectSlug, actionID string) error {
	path := actionPath(projectSlug, actionID)
	return ds.storageDelete(ctx, path)
}

// ListActions returns all action entries for a project.
func (ds *DataStorage) ListActions(ctx context.Context, projectSlug string) ([]*pluginv1.StorageEntry, error) {
	prefix := filepath.Join(projectSlug, ActionsDir) + string(filepath.Separator)
	return ds.storageList(ctx, prefix, "*.md")
}

// ---------- Helpers ----------

// IDFromPath extracts the ID from a storage entry path.
func IDFromPath(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, ".md")
}

// ---------- Low-level storage protocol ----------

func (ds *DataStorage) storageRead(ctx context.Context, path string) (*pluginv1.StorageReadResponse, error) {
	resp, err := ds.client.Send(ctx, &pluginv1.PluginRequest{
		RequestId: helpers.NewUUID(),
		Request: &pluginv1.PluginRequest_StorageRead{
			StorageRead: &pluginv1.StorageReadRequest{
				Path:        path,
				StorageType: "markdown",
			},
		},
	})
	if err != nil {
		return nil, err
	}
	sr := resp.GetStorageRead()
	if sr == nil {
		return nil, fmt.Errorf("unexpected response type for storage read")
	}
	return sr, nil
}

func (ds *DataStorage) storageWrite(ctx context.Context, path string, metadata *structpb.Struct, content []byte, expectedVersion int64) (int64, error) {
	resp, err := ds.client.Send(ctx, &pluginv1.PluginRequest{
		RequestId: helpers.NewUUID(),
		Request: &pluginv1.PluginRequest_StorageWrite{
			StorageWrite: &pluginv1.StorageWriteRequest{
				Path:            path,
				Content:         content,
				Metadata:        metadata,
				ExpectedVersion: expectedVersion,
				StorageType:     "markdown",
			},
		},
	})
	if err != nil {
		return 0, err
	}
	sw := resp.GetStorageWrite()
	if sw == nil {
		return 0, fmt.Errorf("unexpected response type for storage write")
	}
	if !sw.Success {
		return 0, fmt.Errorf("storage write failed: %s", sw.Error)
	}
	return sw.NewVersion, nil
}

func (ds *DataStorage) storageDelete(ctx context.Context, path string) error {
	resp, err := ds.client.Send(ctx, &pluginv1.PluginRequest{
		RequestId: helpers.NewUUID(),
		Request: &pluginv1.PluginRequest_StorageDelete{
			StorageDelete: &pluginv1.StorageDeleteRequest{
				Path:        path,
				StorageType: "markdown",
			},
		},
	})
	if err != nil {
		return err
	}
	sd := resp.GetStorageDelete()
	if sd == nil {
		return fmt.Errorf("unexpected response type for storage delete")
	}
	if !sd.Success {
		return fmt.Errorf("storage delete failed")
	}
	return nil
}

func (ds *DataStorage) storageList(ctx context.Context, prefix, pattern string) ([]*pluginv1.StorageEntry, error) {
	resp, err := ds.client.Send(ctx, &pluginv1.PluginRequest{
		RequestId: helpers.NewUUID(),
		Request: &pluginv1.PluginRequest_StorageList{
			StorageList: &pluginv1.StorageListRequest{
				Prefix:      prefix,
				Pattern:     pattern,
				StorageType: "markdown",
			},
		},
	})
	if err != nil {
		return nil, err
	}
	sl := resp.GetStorageList()
	if sl == nil {
		return nil, fmt.Errorf("unexpected response type for storage list")
	}
	return sl.Entries, nil
}
