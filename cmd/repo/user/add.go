package user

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

// NewAddCmd creates a new `repo user add` command
func NewAddCmd() *cobra.Command {
	var opts render.RendererOptions
	var repo string

	cmd := &cobra.Command{
		Use:   "add <username> <permission>",
		Short: "Add a user as a collaborator to a repository",
		Long:  `Add a specified user as a collaborator to a repository with a given permission (admin, maintain, push, triage, pull).`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]
			permission := args[1]
			if !slices.Contains(gh.PermissionsList, permission) {
				return fmt.Errorf("invalid permission '%s', valid permissions are: {%s}", permission, strings.Join(gh.PermissionsList, "|"))
			}
			repository, err := parser.Repository(parser.RepositoryInput(repo))
			if err != nil {
				return fmt.Errorf("error parsing repository: %w", err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("error creating GitHub client: %w", err)
			}

			ctx := cmd.Context()
			invitation, err := gh.AddRepositoryCollaborator(ctx, client, repository, username, permission)
			if err != nil {
				return fmt.Errorf("failed to add user '%s' to repository: %w", username, err)
			}
			renderer := render.NewRenderer(opts)
			if renderer.HasExporter() || renderer.Markdown {
				return output.RenderStructured(renderer, invitation)
			}
			logger.Info("User added to repository successfully.", "username", username, "repository", parser.GetRepositoryFullName(repository), "permission", permission)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVarP(&repo, "repo", "R", "", "The repository in the format 'owner/repo'")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}
