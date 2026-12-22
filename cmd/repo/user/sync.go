package user

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// NewSyncCmd creates a new `repo user sync` command
func NewSyncCmd() *cobra.Command {
	var dryrun bool
	var opts render.RendererOptions
	var repo string
	var dstHost string

	cmd := &cobra.Command{
		Use:   "sync <dst-repository...>",
		Short: "Sync direct user permissions to multiple destination repos",
		Long:  `Sync direct user collaborator permissions from the source repository to multiple destination repositories. The destination repositories can be specified by their full name ([HOST/]OWNER/REPO).`,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repository, err := parser.Repository(parser.RepositoryInput(repo))
			if err != nil {
				return fmt.Errorf("error parsing repository: %w", err)
			}

			srcClient, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("error creating GitHub client: %w", err)
			}

			ctx := cmd.Context()
			var changes []gh.SyncChange
			for _, dstArg := range args {
				dstRepository, err := parser.Repository(parser.RepositoryInput(dstArg))
				if err != nil {
					return fmt.Errorf("error parsing destination repository %q: %w", dstArg, err)
				}
				if dstHost != "" {
					dstRepository.Host = dstHost
				}
				dstClient := srcClient
				if repository.Host != dstRepository.Host {
					dstClient, err = gh.NewGitHubClientWithRepo(dstRepository)
					if err != nil {
						return fmt.Errorf("error creating destination GitHub client: %w", err)
					}
				}

				if dryrun {
					planned, err := gh.PlanSyncRepoUserPermissions(ctx, srcClient, repository, dstClient, dstRepository)
					if err != nil {
						return fmt.Errorf("failed to plan sync of user permissions to %s: %w", parser.GetRepositoryFullName(dstRepository), err)
					}
					changes = append(changes, planned...)
					continue
				}
				if err := gh.SyncRepoUserPermissions(ctx, srcClient, repository, dstClient, dstRepository); err != nil {
					return fmt.Errorf("failed to sync user permissions to %s: %w", parser.GetRepositoryFullName(dstRepository), err)
				}
				logger.Info("User permissions synced successfully.", "from", parser.GetRepositoryFullName(repository), "to", parser.GetRepositoryFullName(dstRepository))
			}

			if dryrun {
				if err := render.NewRenderer(opts).RenderSyncChanges(changes, nil); err != nil {
					return fmt.Errorf("failed to render planned user permission changes: %w", err)
				}
			}
			return nil
		},
	}

	f := cmd.Flags()
	f.BoolVarP(&dryrun, "dryrun", "n", false, "Dry run: show planned changes without applying them")
	f.StringVarP(&repo, "repo", "R", "", "The repository in the format '[HOST/]OWNER/REPO'")
	f.StringVar(&dstHost, "dst-host", "", "The destination host")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}
