package user

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// NewCheckCmd creates a new `user check` command
func NewCheckCmd() *cobra.Command {
	var opts render.RendererOptions
	var exitCode bool
	var repo string
	var submodules bool

	cmd := &cobra.Command{
		Use:   "check <username>",
		Short: "Check the permission of a user for a repository",
		Long:  `Check the permission level (admin, push, maintain, triage, pull, or none) of a specified user for a repository.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := args[0]

			if exitCode {
				cmd.SilenceUsage = true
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
			hasPermissions := true
			renderer := render.NewRenderer(opts)
			if submodules {
				repoPermissions, _hasPermissions, err := gh.CheckRepositoryPermissionWithSubmodules(ctx, client, repository, username)
				if err != nil {
					return fmt.Errorf("error checking repository permission for user '%s' (submodules): %w", username, err)
				}
				hasPermissions = _hasPermissions
				if err := renderer.RenderPermissions(repoPermissions); err != nil {
					return fmt.Errorf("failed to render repository permissions: %w", err)
				}
			} else {
				permission, err := gh.GetRepositoryPermission(ctx, client, repository, username)
				if err != nil {
					return fmt.Errorf("error checking repository permission for user '%s': %w", username, err)
				}
				if permission.GetPermission() == "none" {
					hasPermissions = false
				}

				if err := renderer.RenderPermission(permission); err != nil {
					return fmt.Errorf("failed to render repository permission: %w", err)
				}
			}

			if !hasPermissions && exitCode {
				cmd.SilenceErrors = true
				return fmt.Errorf("user '%s' has no permissions for the repository", username)
			}

			return nil
		},
	}

	f := cmd.Flags()
	f.BoolVar(&exitCode, "exit-code", false, "Return an exit code of 1 if the user has no permissions")
	f.BoolVar(&submodules, "submodules", false, "Also check permissions for submodules")
	f.StringVarP(&repo, "repo", "R", "", "The repository in the format 'owner/repo'")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}
