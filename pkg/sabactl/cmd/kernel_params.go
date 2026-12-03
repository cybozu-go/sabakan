package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/cybozu-go/sabakan/v3"
)

var kernelParamsOS string

var kernelParamsCmd = &cobra.Command{
	Use:   "kernel-params",
	Short: "manage kernel parameters",
	Long:  `Manage kernel parameters in sabakan.`,
	RunE:  dummyRunFunc,
}

var kernelParamsGetCmd = &cobra.Command{
	Use:   "get",
	Short: "get current kernel parameters",
	Long:  `Get current kernel parameters configured in sabakan.`,

	RunE: func(cmd *cobra.Command, args []string) error {
		params, err := httpApi.KernelParamsGet(cmd.Context(), kernelParamsOS)
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), params)
		return nil
	},
}

var kernelParamsSetCmd = &cobra.Command{
	Use:   "set PARAMS",
	Short: "set new kernel parameters",
	Long:  `Set new kernel parameters to sabakan.`,
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {
		params := args[0]
		return httpApi.KernelParamsSet(cmd.Context(), kernelParamsOS, sabakan.KernelParams(params))
	},
}

func init() {
	kernelParamsCmd.Flags().StringVar(&kernelParamsOS, "os", "coreos", "OS identifier")

	kernelParamsCmd.AddCommand(kernelParamsGetCmd)
	kernelParamsCmd.AddCommand(kernelParamsSetCmd)
	rootCmd.AddCommand(kernelParamsCmd)
}
