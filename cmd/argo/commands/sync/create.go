package sync

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/argoproj/argo-workflows/v4/cmd/argo/commands/client"
	syncpkg "github.com/argoproj/argo-workflows/v4/pkg/apiclient/sync"
	"github.com/argoproj/argo-workflows/v4/util/errors"
)

func NewCreateCommand() *cobra.Command {
	opts := syncOpts{}

	command := &cobra.Command{
		Use:   "create",
		Short: "Create a sync limit",
		Args:  cobra.ExactArgs(1),
		Example: `
# Create a database sync limit:
	argo sync create my-key --type database --limit 10

# Create a configmap sync limit:
	argo sync create my-key --type configmap --cm-name my-configmap --limit 10
`,

		RunE: func(cmd *cobra.Command, args []string) error {
			return CreateSyncLimitCommand(cmd.Context(), args[0], &opts)
		},
	}

	command.Flags().Int32Var(&opts.limit, "limit", 0, "Sync limit")
	opts.addTypeFlags(command)

	errors.CheckError(command.Context(), command.MarkFlagRequired("limit"))

	return command
}

func CreateSyncLimitCommand(ctx context.Context, key string, cliOpts *syncOpts) error {
	ctx, serviceClient, err := newSyncServiceClient(ctx)
	if err != nil {
		return err
	}

	req := &syncpkg.CreateSyncLimitRequest{
		CmName:    cliOpts.cmName,
		Namespace: client.Namespace(ctx),
		Key:       key,
		Limit:     cliOpts.limit,
		Type:      cliOpts.configType(),
	}

	resp, err := serviceClient.CreateSyncLimit(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to create sync limit: %w", err)
	}

	fmt.Printf("Sync limit created\n")
	printSyncLimit(resp.Key, resp.CmName, resp.Namespace, resp.Limit, resp.Type)

	return nil
}
