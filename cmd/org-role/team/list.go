package team

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func NewListCmd() *cobra.Command {
	var opts render.RendererOptions
	var owner string
	var nameOnly bool

	cmd := &cobra.Command{
		Use:     "list <org-role-name>",
		Short:   "List teams assigned to a specific organization role",
		Long:    `Retrieve and display a list of all teams assigned to a specific role in the organization.`,
		Aliases: []string{"ls"},
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			role := args[0]
			repository, err := parser.Repository(parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("error parsing repository: %w", err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("error creating GitHub client: %w", err)
			}

			ctx := cmd.Context()
			teams, err := gh.ListTeamsAssignedToRole(ctx, client, repository, role)
			if err != nil {
				return fmt.Errorf("failed to list teams assigned to role '%s': %w", role, err)
			}

			renderer := render.NewRenderer(opts)
			if nameOnly {
				return renderer.RenderNames(teams)
			}
			return renderer.RenderTeams(teams, nil)
		},
	}

	f := cmd.Flags()
	f.BoolVar(&nameOnly, "name-only", false, "Output only team names")
	f.StringVar(&owner, "owner", "", "Organization ([HOST/]OWNER)")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}
