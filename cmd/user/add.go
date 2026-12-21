package user

import (
	"fmt"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-team-kit/internal/output"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func NewAddCmd() *cobra.Command {
	var opts render.RendererOptions
	var owner string
	var role string

	cmd := &cobra.Command{
		Use:   "add <username>",
		Short: "Add a user to the organization",
		Long:  `Add a specified user to the organization using the role and username.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]

			repository, err := parser.Repository(parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("failed to parse owner: %w", err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("failed to create GitHub client: %w", err)
			}

			ctx := cmd.Context()
			user, err := gh.AddOrUpdateOrgMember(ctx, client, repository, username, role)
			if err != nil {
				return fmt.Errorf("failed to set organization membership: %w", err)
			}

			renderer := render.NewRenderer(opts)
			if renderer.HasExporter() || renderer.Markdown {
				return output.RenderUser(renderer, user)
			}
			logger.Info("User added to organization successfully.", "username", *user.Login, "owner", owner, "role", *user.RoleName)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&owner, "owner", "", "Organization ([HOST/]OWNER)")
	cmdutil.StringEnumFlag(cmd, &role, "role", "r", gh.TeamMembershipRoleMember, gh.OrgMembershipList, "Role to assign to the user (default: member)")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}
