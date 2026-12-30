package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/Hongwei-name/zerok-cli/internal/scaffold"
	"github.com/spf13/cobra"
)

func newListCommand(catalog *scaffold.Catalog) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "查看所有内置项目模板",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			descriptors := catalog.Templates()
			if len(descriptors) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "当前没有可用模板")
				return err
			}
			writer := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			if _, err := fmt.Fprintln(writer, "TEMPLATE ID\tDESCRIPTION"); err != nil {
				return err
			}
			for _, descriptor := range descriptors {
				if _, err := fmt.Fprintf(writer, "%s\t%s\n", descriptor.ID, descriptor.Summary); err != nil {
					return err
				}

			}
			return writer.Flush()
		},
	}
}
