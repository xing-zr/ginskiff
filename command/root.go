package command

import (
	"github.com/spf13/cobra"
	"github.com/xing-zr/ginskiff/app"
)

func Execute() error {
	return newRoot().Execute()
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "ginskiff",
		Short: "Start the HTTP server",
		Run: func(cmd *cobra.Command, args []string) {
			app.Init(".")
			server := app.Server{}
			server.Run()
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(newMigrate(), newSeed())
	return root
}
