package repo

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func NewCheckCmd() *cobra.Command {
	var opts render.RendererOptions
	var repo string
	var exitCode bool
	var submodules bool

	cmd := &cobra.Command{
		Use:   "check <team-slug>",
		Short: "Checks whether a team permission for a repository.",
		Long:  `Checks whether a team has admin, push, maintain, triage, pull, or none permission for a repository.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			teamSlug := args[0]
			repository, err := parser.Repository(parser.RepositoryInput(repo))
			if exitCode {
				cmd.SilenceUsage = true
			}
			if err != nil {
				return fmt.Errorf("error parsing repository: %w", err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("error creating GitHub client: %w", err)
			}

			ctx := cmd.Context()
			hasPermission := false
			renderer := render.NewRenderer(opts)
			if submodules {
				teamRepos, _hasPermission, err := gh.CheckTeamPermissionsWithSubmodules(ctx, client, repository, teamSlug)
				if err != nil {
					return fmt.Errorf("failed to check team permissions for submodules: %w", err)
				}

				hasPermission = _hasPermission
				if err := renderer.RenderPermissions(teamRepos); err != nil {
					return fmt.Errorf("failed to render team permissions: %w", err)
				}
			} else {
				teamRepo, _hasPermission, err := gh.CheckTeamPermissions(ctx, client, repository, teamSlug)
				if err != nil {
					return fmt.Errorf("failed to check team permissions: %w", err)
				}

				hasPermission = _hasPermission
				if err := renderer.RenderPermission(teamRepo); err != nil {
					return fmt.Errorf("failed to render team permission: %w", err)
				}
			}

			if !hasPermission && exitCode {
				cmd.SilenceErrors = true
				return fmt.Errorf("no team permissions found for the specified repository")
			}
			return nil
		},
	}

	f := cmd.Flags()
	f.BoolVar(&exitCode, "exit-code", false, "Exit with a status code based on the result")
	f.BoolVar(&submodules, "submodules", false, "Also check permissions for submodules")
	f.StringVarP(&repo, "repo", "R", "", "The repository in the format 'owner/repo'")
	cmdflags.AddRendererFormatFlags(cmd, &opts)

	return cmd
}
