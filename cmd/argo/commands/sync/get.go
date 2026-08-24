package sync

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/argoproj/argo-workflows/v4/cmd/argo/commands/client"
	syncpkg "github.com/argoproj/argo-workflows/v4/pkg/apiclient/sync"
)

func NewGetCommand() *cobra.Command {
	opts := syncOpts{}
	command := &cobra.Command{
		Use:   "get",
		Short: "Get a sync limit",
		Args:  cobra.ExactArgs(1),
		Example: `
# Get a database sync limit
	argo sync get my-key --type database

# Get a configmap sync limit
	argo sync get my-key --type configmap --cm-name my-configmap
`,

		RunE: func(cmd *cobra.Command, args []string) error {
			return GetSyncLimitCommand(cmd.Context(), args[0], &opts)
		},
	}

	opts.addTypeFlags(command)

	return command
}

func GetSyncLimitCommand(ctx context.Context, key string, cliOpts *syncOpts) error {
	ctx, serviceClient, err := newSyncServiceClient(ctx)
	if err != nil {
		return err
	}

	req := &syncpkg.GetSyncLimitRequest{
		CmName:    cliOpts.cmName,
		Namespace: client.Namespace(ctx),
		Key:       key,
		Type:      cliOpts.configType(),
	}

	resp, err := serviceClient.GetSyncLimit(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to get sync limit: %w", err)
	}

	printSyncLimit(resp.Key, resp.CmName, resp.Namespace, resp.Limit, resp.Type)
	return nil
}
