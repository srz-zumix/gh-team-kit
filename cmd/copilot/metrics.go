package copilot

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

type MetricsOptions struct {
	Since string
	Until string
	render.RendererOptions
}

func NewMetricsCmd() *cobra.Command {
	opts := &MetricsOptions{}
	var owner string
	cmd := &cobra.Command{
		Use:   "metrics <team-slug>",
		Short: "Show Copilot metrics for a team",
		Long:  "Show GitHub Copilot metrics for a specific team in an organization.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var since, until *time.Time
			if opts.Since != "" {
				t, err := time.Parse(time.RFC3339, opts.Since)
				if err != nil {
					return fmt.Errorf("invalid since: %w", err)
				}
				since = &t
			}
			if opts.Until != "" {
				t, err := time.Parse(time.RFC3339, opts.Until)
				if err != nil {
					return fmt.Errorf("invalid until: %w", err)
				}
				until = &t
			}
			repository, teamSlug, err := parser.RepositoryWithTeamSlugs(args[0], parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("error parsing repository with team slug: %w", err)
			}

			client, err := gh.NewGitHubClientWithRepo(repository)
			if err != nil {
				return fmt.Errorf("failed to create GitHub client: %w", err)
			}

			ctx := cmd.Context()
			metrics, err := gh.GetCopilotTeamMetrics(ctx, client, repository.Owner, teamSlug, since, until)
			if err != nil {
				return fmt.Errorf("failed to get Copilot metrics: %w", err)
			}
			renderer := render.NewRenderer(opts.RendererOptions)
			return renderer.RenderCopilotMetrics(metrics, nil)
		},
	}
	f := cmd.Flags()
	f.StringVar(&owner, "owner", "", "Organization ([HOST/]OWNER, optional)")
	f.StringVar(&opts.Since, "since", "", "Start date (RFC3339, optional)")
	f.StringVar(&opts.Until, "until", "", "End date (RFC3339, optional)")
	cmdflags.AddRendererFormatFlags(cmd, &opts.RendererOptions)
	return cmd
}
