package command

import (
	"github.com/spf13/cobra"
	"github.com/xing-zr/ginskiff/app"
	"github.com/xing-zr/ginskiff/database/seeds"
)

func newSeed() *cobra.Command {
	return &cobra.Command{
		Use:   "seed <name>",
		Short: "Seed the database",
		Long:  "name is a seeder method. Pass all to run every seeder.",
		Example: `  ginskiff seed all
  ginskiff seed Users`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Init(".")
			if args[0] == "all" {
				seeds.SeedAll()
				return nil
			}
			if err := seeds.SeedSingle(args[0]); err != nil {
				cmd.SilenceUsage = true
				return err
			}
			return nil
		},
	}
}
