package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func ValidateFlags(cmd *cobra.Command, flags ...string) error {
	fmt.Println(flags)
	for _, f := range flags {
		flagErr := cmd.MarkFlagRequired(f)
		if flagErr != nil {
			return flagErr
		}
	}

	return nil
}
