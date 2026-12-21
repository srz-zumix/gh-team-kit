package member

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// NewSyncCmd creates the `member sync` command for synchronizing team members
func NewSyncCmd() *cobra.Command {
	var owner string
	var dryrun bool
	var opts render.RendererOptions

	cmd := &cobra.Command{
		Use:   "sync <[[host/]owner/]src-team-slug> <[[host/]owner/]dst-team-slug>",
		Short: "Sync members from source team to destination team",
		Long:  `Sync members from the source team to the destination team. Members in the source team will be added to the destination team, and members not in the source team will be removed from the destination team.`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			srcTeam := args[0]
			dstTeam := args[1]
			srcRepo, srcTeamSlug, err := parser.RepositoryWithTeamSlugs(srcTeam, parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("error parsing source team: %w", err)
			}
			dstRepo, dstTeamSlug, err := parser.RepositoryWithTeamSlugs(dstTeam, parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("error parsing destination team: %w", err)
			}

			srcClient, dstClient, err := gh.NewGitHubClientWith2Repos(srcRepo, dstRepo)
			if err != nil {
				return fmt.Errorf("error creating GitHub client: %w", err)
			}

			ctx := cmd.Context()
			if dryrun {
				changes, err := gh.PlanSyncTeamMembers(ctx, srcClient, srcRepo, srcTeamSlug, dstClient, dstRepo, dstTeamSlug)
				if err != nil {
					return fmt.Errorf("failed to plan sync of team members: %w", err)
				}
				if err := render.NewRenderer(opts).RenderSyncChanges(changes, nil); err != nil {
					return fmt.Errorf("failed to render planned team member changes: %w", err)
				}
				return nil
			}
			if err := gh.SyncTeamMembers(ctx, srcClient, srcRepo, srcTeamSlug, dstClient, dstRepo, dstTeamSlug); err != nil {
				return fmt.Errorf("failed to sync team members: %w", err)
			}
			logger.Info("Members synced successfully.", "from", srcTeam, "to", dstTeam)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&owner, "owner", "", "Default organization ([HOST/]OWNER)")
	f.BoolVarP(&dryrun, "dryrun", "n", false, "Dry run: show planned changes without applying them")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}
