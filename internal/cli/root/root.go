package root

import (
	"fmt"
	"os"

	"github.com/gentcod/db-admin/internal/cli/root/add"
	"github.com/gentcod/db-admin/internal/cli/root/grant"
	"github.com/gentcod/db-admin/internal/cli/root/list"
	"github.com/gentcod/db-admin/internal/cli/root/query"
	"github.com/gentcod/db-admin/internal/cli/root/remove"
	"github.com/gentcod/db-admin/internal/cli/root/revoke"
	"github.com/gentcod/db-admin/internal/pkg/utils"
	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:          "dbadmin",
	SilenceUsage: true,
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
	Short: "DbAdmin is a CLI database privilege manager",
	Long:  `A CLI for managing your database privilege or access right without the hassle of running SQL queries.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to DbAdmin CLI. Use h or help for help.")
		fmt.Println()
	},
}

func init() {
	availableCmds := []*cobra.Command{
		add.AddCmd,
		remove.RemoveCmd,
		grant.GrantCmd,
		revoke.RevokeCmd,
		query.QueryCmd,
		list.ListCmd,
	}

	RootCmd.SetHelpCommand(HelpCmd)
	RootCmd.AddCommand(availableCmds...)
}

func Execute() {
	defer utils.ResetCommandFlags(RootCmd)
	if err := RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
