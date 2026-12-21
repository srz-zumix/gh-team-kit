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
	"github.com/srz-zumix/go-gh-extension/pkg/settings"
)

func NewImportCmd() *cobra.Command {
	var opts render.RendererOptions
	var dryrun bool
	var verify bool
	var host string
	var owner string
	var noRemoveExtraMembers bool
	var skipExistingTeamSettings bool

	var mapFile string
	var ignoreErrors bool

	var cmd = &cobra.Command{
		Use:   "import <input>",
		Short: "Import team information",
		Long: `Read and apply team information to the specified organization.

<input>: Path to a YAML configuration file produced by 'export', or '-' to read from standard input.
When --usermap is specified, source logins are automatically converted to target logins using the mapping file (as produced by 'user map').`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := args[0]
			repository, err := parser.Repository(parser.RepositoryOwnerWithHost(owner))
			if err != nil {
				return fmt.Errorf("error parsing repository: %w", err)
			}

			if host != "" {
				repository.Host = host
			}

			importer, err := config.NewImporter(cmd.Context(), repository)
			if err != nil {
				return fmt.Errorf("error creating importer: %w", err)
			}
			importer.NoRemoveExtraMembers = noRemoveExtraMembers
			importer.SkipExistingTeamSettings = skipExistingTeamSettings
			var organizationConfig *config.OrganizationConfig
			if input == "-" {
				organizationConfig, err = importer.Read(os.Stdin)
			} else {
				organizationConfig, err = importer.ReadFile(input)
			}
			if err != nil {
				return fmt.Errorf("error importing teams: %w", err)
			}
			// Load mapping file if specified
			if mapFile != "" {
				compiledMappings, err := settings.NewCompiledMappingsFromFile(mapFile)
				if err != nil {
					return fmt.Errorf("error loading mapping file '%s': %w", mapFile, err)
				}
				if err := config.ApplyUserMappingFn(organizationConfig, compiledMappings.ResolveSrc); err != nil {
					return fmt.Errorf("error applying user mapping: %w", err)
				}
			}

			if dryrun || verify {
				if err := organizationConfig.Verify(); err != nil {
					return fmt.Errorf("error verifying imported organization config: %w", err)
				}
			}
			if dryrun {
				logger.Info("Dry run completed. No changes were made.")
			} else {
				err = importer.Import(organizationConfig)
				if err != nil {
					if !ignoreErrors {
						return fmt.Errorf("error applying organization config: %w", err)
					}
					logger.Warn("error applying organization config", "error", err)
				}
				logger.Info("Teams imported successfully.")
			}

			renderer := render.NewRenderer(opts)
			if opts.Exporter != nil {
				return renderer.RenderExportedData(organizationConfig)
			}
			if renderer.Markdown {
				if err := organizationConfig.WriteMarkdown(renderer.IO.Out); err != nil {
					return fmt.Errorf("error exporting organization config as Markdown: %w", err)
				}
				return nil
			}
			if opts.Format == "yaml" {
				err = organizationConfig.Write(os.Stdout)
				if err != nil {
					return fmt.Errorf("error exporting organization config: %w", err)
				}
				return nil
			}
			return nil
		},
	}

	f := cmd.Flags()
	f.BoolVarP(&dryrun, "dryrun", "n", false, "Perform a dry run: verify configuration but do not apply team changes")
	f.BoolVar(&verify, "verify", false, "Verify configuration before applying changes (implied by --dryrun)")
	f.StringVar(&owner, "owner", "", "Organization ([HOST/]OWNER)")
	f.StringVarP(&host, "host", "H", "", "Specify the GitHub host")
	f.StringVar(&mapFile, "usermap", "", "User mapping file (as produced by 'user map') for login conversion during import")
	f.BoolVar(&noRemoveExtraMembers, "no-remove-extra-members", false, "Skip removing existing team members that are not in the imported configuration; this does not affect removals required when setting an external group")
	f.BoolVar(&skipExistingTeamSettings, "skip-existing-team-settings", false, "Keep settings (name, description, privacy, notification, parent, code review, external group) of existing teams; only missing teams are created, and members, repositories and org roles are still applied (member changes are skipped for existing teams connected to an external group)")
	f.BoolVar(&ignoreErrors, "ignore-errors", false, "Continue without exiting on error during import")

	cmdflags.AddFormatFlags(cmd, &opts, "", []string{"yaml", render.FormatMarkdown, render.FormatMarkdownShort})

	return cmd
}

func init() {
	rootCmd.AddCommand(NewImportCmd())
}
