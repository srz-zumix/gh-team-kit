package member

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-team-kit/internal/output"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func NewRoleCmd() *cobra.Command {
	var opts render.RendererOptions
	var owner string

	cmd := &cobra.Command{
		Use:   "role <team-slug> <username> <role>",
		Short: "Change the role of a user in a team",
		Long:  `Change the role of a specified user in the specified team in the organization.`,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := cobra.ExactArgs(3)(cmd, args); err != nil {
				return err
			}
			role := args[2]
			if slices.Contains(gh.TeamMembershipList, role) {
				return nil
			}
			return fmt.Errorf("invalid role '%s', valid roles are: {%s}", role, strings.Join(gh.TeamMembershipList, "|"))
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[1]
			role := args[2]

			repository, teamSlug, err := parser.RepositoryWithTeamSlugs(args[0], parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("error parsing repository with team slug: %w", err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("error creating GitHub client: %w", err)
			}

			ctx := cmd.Context()
			membership, err := gh.UpdateTeamMemberRole(ctx, client, repository, teamSlug, username, role)
			if err != nil {
				return fmt.Errorf("error updating team member role: %w", err)
			}

			renderer := render.NewRenderer(opts)
			if renderer.HasExporter() || renderer.Markdown {
				return output.RenderStructured(renderer, membership)
			}

			if *membership.Role == "maintainer" && role != "maintainer" {
				orgMembership, err := gh.GetOrgMembership(ctx, client, repository, username)
				if err != nil {
					return fmt.Errorf("error getting organization membership: %w", err)
				}
				if orgMembership != nil && *orgMembership.Role == "admin" {
					fmt.Print("Warning: This action has no effect on organization owners.\n")
				} else {
					return fmt.Errorf("failed to change role for user '%s' in team '%s'", username, teamSlug)
				}
			}

			logger.Info("User role updated successfully in team.", "team-slug", teamSlug, "username", username, "role", *membership.Role)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&owner, "owner", "", "Organization ([HOST/]OWNER)")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}
