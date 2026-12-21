package hovercard

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func NewRepoCmd() *cobra.Command {
	var opts render.RendererOptions
	var repo string
	cmd := &cobra.Command{
		Use:   "repo [username]",
		Short: "Get repository hovercard for a user",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			username := ""
			if len(args) > 0 {
				username = args[0]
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
			r, err := gh.GetRepository(ctx, client, repository)
			if err != nil {
				return fmt.Errorf("failed to get repository '%s': %w", repo, err)
			}

			id := fmt.Sprintf("%d", *r.ID)
			hovercard, err := gh.GetUserHovercard(ctx, client, username, "repository", id)
			if err != nil {
				return fmt.Errorf("failed to get hovercard for user '%s': %w", username, err)
			}
			renderer := render.NewRenderer(opts)
			return renderer.RenderHovercard(hovercard)
		},
	}

	f := cmd.Flags()
	f.StringVarP(&repo, "repo", "R", "", "Repository in the format 'owner/repo'")
	cmdflags.AddRendererFormatFlags(cmd, &opts)
	return cmd
}
