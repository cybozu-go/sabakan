package cmd

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"

	"github.com/cybozu-go/sabakan/v3"
)

var ipamConfigFile string

var ipamCmd = &cobra.Command{
	Use:   "ipam",
	Short: "managa IPAM configurations",
	Long:  `Get and set IPAM configurations.`,
	RunE:  dummyRunFunc,
}

var ipamGetCmd = &cobra.Command{
	Use:   "get",
	Short: "dump current IPAM configuration",
	Long:  `Dump current IPAM configuration in sabakan.`,

	RunE: func(cmd *cobra.Command, args []string) error {
		conf, err := httpApi.IPAMConfigGet(cmd.Context())
		if err != nil {
			return err
		}
		e := json.NewEncoder(cmd.OutOrStdout())
		e.SetIndent("", "  ")
		return e.Encode(conf)
	},
}

var ipamSetCmd = &cobra.Command{
	Use:   "set -f FILE",
	Short: "update IPAM configuration",
	Long:  `Update IPAM configuration from FILE.`,

	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.Open(ipamConfigFile)
		if err != nil {
			return err
		}
		defer f.Close()

		var conf sabakan.IPAMConfig
		err = json.NewDecoder(f).Decode(&conf)
		if err != nil {
			return err
		}

		return httpApi.IPAMConfigSet(cmd.Context(), &conf)
	},
}

func init() {
	ipamSetCmd.Flags().StringVarP(&ipamConfigFile, "file", "f", "", "IPAM configuration in json")
	_ = ipamSetCmd.MarkFlagRequired("file")

	ipamCmd.AddCommand(ipamGetCmd)
	ipamCmd.AddCommand(ipamSetCmd)
	rootCmd.AddCommand(ipamCmd)
}
