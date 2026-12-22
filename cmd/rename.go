package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-team-kit/internal/output"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func NewRenameCmd() *cobra.Command {
	var opts render.RendererOptions
	var owner string

	cmd := &cobra.Command{
		Use:     "rename <team-slug> <new-name>",
		Short:   "Rename an existing team",
		Long:    `Rename an existing team in the specified organization to a new name.`,
		Aliases: []string{"rn"},
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			newName := args[1]

			repository, teamSlug, err := parser.RepositoryWithTeamSlugs(args[0], parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("error parsing repository with team slug: %w", err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("error creating GitHub client: %w", err)
			}

			ctx := cmd.Context()
			team, err := gh.RenameTeam(ctx, client, repository, teamSlug, newName)
			if err != nil {
				return fmt.Errorf("failed to rename team: %w", err)
			}

			renderer := render.NewRenderer(opts)
			if renderer.HasExporter() || renderer.Markdown {
				return output.RenderTeam(renderer, team)
			}

			logger.Info("Team renamed successfully.", "before", teamSlug, "after", newName)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&owner, "owner", "", "Organization ([HOST/]OWNER)")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}

func init() {
	rootCmd.AddCommand(NewRenameCmd())
}
