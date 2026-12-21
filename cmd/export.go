package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/gh-team-kit/config"
	"github.com/srz-zumix/go-gh-extension/pkg/cmdflags"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func NewExportCmd() *cobra.Command {
	var opts render.RendererOptions
	var output string
	var host string
	var owner string
	var noExportRepositories bool
	var noExportGroup bool
	var noExportOrgRoles bool
	var noSuspended bool

	var cmd = &cobra.Command{
		Use:   "export",
		Short: "Export team information",
		Long:  `Retrieve and display team information from the specified organization.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repository, err := parser.Repository(parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("error parsing repository: %w", err)
			}

			if host != "" {
				repository.Host = host
			}

			exporter, err := config.NewExporter(cmd.Context(), repository)
			if err != nil {
				return fmt.Errorf("error creating exporter: %w", err)
			}
			organizationConfig, err := exporter.Export(&config.ExportOptions{
				IsExportRepositories: !noExportRepositories,
				IsExportGroup:        !noExportGroup,
				IsExportOrgRoles:     !noExportOrgRoles,
				ExcludeSuspended:     noSuspended,
			})
			if err != nil {
				return fmt.Errorf("error exporting teams: %w", err)
			}

			renderer := render.NewRenderer(opts)
			if opts.Exporter != nil {
				return renderer.RenderExportedData(organizationConfig)
			}

			if output == "" || output == "-" {
				output = "stdout"
				if renderer.Markdown {
					err = organizationConfig.WriteMarkdown(renderer.IO.Out)
				} else {
					err = organizationConfig.Write(os.Stdout)
				}
			} else if renderer.Markdown {
				err = organizationConfig.WriteMarkdownFile(output)
			} else {
				err = organizationConfig.WriteFile(output)
			}
			if err != nil {
				return fmt.Errorf("error writing organization config to file: %w", err)
			}
			logger.Info("Export completed successfully.", "output", output)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVarP(&output, "output", "o", "", "Output file for exported team data")
	f.StringVar(&owner, "owner", "", "Organization ([HOST/]OWNER)")
	f.StringVarP(&host, "host", "H", "", "Specify the GitHub host")
	f.BoolVar(&noExportRepositories, "no-export-repositories", false, "Specify whether to export repositories")
	f.BoolVar(&noExportGroup, "no-export-group", false, "Specify whether to export external group connections")
	f.BoolVar(&noExportOrgRoles, "no-export-org-roles", false, "Specify whether to export custom organization roles")
	f.BoolVar(&noSuspended, "no-suspended", false, "Exclude suspended users from export")

	cmdflags.AddFormatFlags(cmd, &opts, "", []string{"yaml", render.FormatMarkdown, render.FormatMarkdownShort})

	return cmd
}

func init() {
	rootCmd.AddCommand(NewExportCmd())
}
