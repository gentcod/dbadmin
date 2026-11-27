package root

import (
	"fmt"

	"github.com/spf13/cobra"
)

var HelpCmd = &cobra.Command{
	Use:     "help [command]",
	Aliases: []string{"h"},
	Short:   "Use this to get more information",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			target, _, err := RootCmd.Find(args)
			if err != nil || target == nil || target == RootCmd {
				return fmt.Errorf("unknown help topic: %v", args)
			}
			return target.Help()
		}
		fmt.Println("\nDbAdmin help guide: ")
		fmt.Println()
		return RootCmd.Help()
	},
}
