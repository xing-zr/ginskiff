package command

import (
	"github.com/spf13/cobra"
	"github.com/xing-zr/ginskiff/app"
	"github.com/xing-zr/ginskiff/database"
)

func newMigrate() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Migrate the database",
		Run: func(cmd *cobra.Command, args []string) {
			app.Init(".")
			database.Migration()
		},
	}
}
