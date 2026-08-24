package sync

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/argoproj/argo-workflows/v4/cmd/argo/commands/client"
	syncpkg "github.com/argoproj/argo-workflows/v4/pkg/apiclient/sync"
	"github.com/argoproj/argo-workflows/v4/util/errors"
)

func NewUpdateCommand() *cobra.Command {
	opts := syncOpts{}

	command := &cobra.Command{
		Use:   "update",
		Short: "Update a configmap sync limit",
		Args:  cobra.ExactArgs(1),
		Example: `
# Update a database sync limit
	argo sync update my-key --type database --size-limit 20

# Update a configmap sync limit
	argo sync update my-key --type configmap --cm-name my-configmap --size-limit 20
`,

		RunE: func(cmd *cobra.Command, args []string) error {
			return UpdateSyncLimitCommand(cmd.Context(), args[0], &opts)
		},
	}

	command.Flags().Int32Var(&opts.limit, "limit", 0, "Limit of the sync limit")
	opts.addTypeFlags(command)

	errors.CheckError(command.Context(), command.MarkFlagRequired("limit"))

	return command
}

func UpdateSyncLimitCommand(ctx context.Context, key string, cliOpts *syncOpts) error {
	ctx, serviceClient, err := newSyncServiceClient(ctx)
	if err != nil {
		return err
	}

	req := &syncpkg.UpdateSyncLimitRequest{
		CmName:    cliOpts.cmName,
		Namespace: client.Namespace(ctx),
		Key:       key,
		Limit:     cliOpts.limit,
		Type:      cliOpts.configType(),
	}

	resp, err := serviceClient.UpdateSyncLimit(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to update sync limit: %w", err)
	}

	fmt.Printf("Sync limit updated\n")
	printSyncLimit(resp.Key, resp.CmName, resp.Namespace, resp.Limit, resp.Type)
	return nil
}
