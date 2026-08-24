package sync

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/argoproj/argo-workflows/v4/cmd/argo/commands/client"
	syncpkg "github.com/argoproj/argo-workflows/v4/pkg/apiclient/sync"
	"github.com/argoproj/argo-workflows/v4/util/errors"
)

// syncOpts are the flags shared by the sync limit commands, not every command uses every flag
type syncOpts struct {
	limit    int32  // --limit
	syncType string // --type
	cmName   string // --cm-name
}

// addTypeFlags adds the sync type flags, which every sync limit command has, and validates them before the command runs
func (o *syncOpts) addTypeFlags(command *cobra.Command) {
	command.Flags().StringVar(&o.syncType, "type", "", "Type of sync limit (database or configmap)")
	command.Flags().StringVar(&o.cmName, "cm-name", "", "ConfigMap name (required if type is configmap)")
	command.PreRunE = func(cmd *cobra.Command, args []string) error {
		o.syncType = strings.ToUpper(o.syncType)
		return validateFlags(o.syncType, o.cmName)
	}
	errors.CheckError(command.Context(), command.MarkFlagRequired("type"))
}

// configType is the sync limit type as understood by the API
func (o *syncOpts) configType() syncpkg.SyncConfigType {
	return syncpkg.SyncConfigType(syncpkg.SyncConfigType_value[o.syncType])
}

// newSyncServiceClient connects to the API and returns a client for the sync limit service
func newSyncServiceClient(ctx context.Context) (context.Context, syncpkg.SyncServiceClient, error) {
	ctx, apiClient, err := client.NewAPIClient(ctx)
	if err != nil {
		return ctx, nil, err
	}
	serviceClient, err := apiClient.NewSyncServiceClient(ctx)
	if err != nil {
		return ctx, nil, err
	}
	return ctx, serviceClient, nil
}

func validateFlags(syncType, cmName string) error {
	if _, ok := syncpkg.SyncConfigType_value[syncType]; !ok {
		return fmt.Errorf("--type must be either 'database' or 'configmap'")
	}

	if syncType == syncpkg.SyncConfigType_CONFIGMAP.String() && cmName == "" {
		return fmt.Errorf("--cm-name is required when type is configmap")
	}

	return nil
}

func printSyncLimit(key, cmName, namespace string, limit int32, syncType syncpkg.SyncConfigType) {
	fmt.Printf("Key: %s\n", key)
	fmt.Printf("Type: %s\n", strings.ToLower(syncType.String()))
	if syncType == syncpkg.SyncConfigType_CONFIGMAP {
		fmt.Printf("ConfigMap Name: %s\n", cmName)
	}
	fmt.Printf("Namespace: %s\n", namespace)
	fmt.Printf("Limit: %d\n", limit)
}
