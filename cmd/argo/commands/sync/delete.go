package sync

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/argoproj/argo-workflows/v4/cmd/argo/commands/client"
	syncpkg "github.com/argoproj/argo-workflows/v4/pkg/apiclient/sync"
)

func NewDeleteCommand() *cobra.Command {
	opts := syncOpts{}

	command := &cobra.Command{
		Use:   "delete",
		Short: "Delete a sync limit",
		Args:  cobra.ExactArgs(1),
		Example: `
# Delete a database sync limit
	argo sync delete my-key --type database

# Delete a configmap sync limit
	argo sync delete my-key --type configmap --cm-name my-configmap
`,

		RunE: func(cmd *cobra.Command, args []string) error {
			return DeleteSyncLimitCommand(cmd.Context(), args[0], &opts)
		},
	}

	opts.addTypeFlags(command)

	return command
}

func DeleteSyncLimitCommand(ctx context.Context, key string, opts *syncOpts) error {
	ctx, serviceClient, err := newSyncServiceClient(ctx)
	if err != nil {
		return err
	}

	req := &syncpkg.DeleteSyncLimitRequest{
		CmName:    opts.cmName,
		Namespace: client.Namespace(ctx),
		Key:       key,
		Type:      opts.configType(),
	}

	if _, err := serviceClient.DeleteSyncLimit(ctx, req); err != nil {
		return fmt.Errorf("failed to delete sync limit: %w", err)
	}

	fmt.Printf("Sync limit deleted\n")
	return nil
}
