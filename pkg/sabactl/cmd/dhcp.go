package cmd

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"

	"github.com/cybozu-go/sabakan/v3"
)

var dhcpConfigFile string

var dhcpCmd = &cobra.Command{
	Use:   "dhcp",
	Short: "manage DHCP configurations",
	Long:  `Get and set DHCP configurations in sabakan.`,
	RunE:  dummyRunFunc,
}

var dhcpGetCmd = &cobra.Command{
	Use:   "get",
	Short: "dump current DHCP configuration",
	Long:  `Dump current DHCP configuration in sabakan.`,

	RunE: func(cmd *cobra.Command, args []string) error {
		conf, err := httpApi.DHCPConfigGet(cmd.Context())
		if err != nil {
			return err
		}
		e := json.NewEncoder(cmd.OutOrStdout())
		e.SetIndent("", "  ")
		return e.Encode(conf)
	},
}

var dhcpSetCmd = &cobra.Command{
	Use:   "set -f FILE",
	Short: "update DHCP configuration",
	Long:  `Update DHCP configuration from FILE.`,

	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.Open(dhcpConfigFile)
		if err != nil {
			return err
		}
		defer f.Close()

		var conf sabakan.DHCPConfig
		err = json.NewDecoder(f).Decode(&conf)
		if err != nil {
			return err
		}

		return httpApi.DHCPConfigSet(cmd.Context(), &conf)
	},
}

func init() {
	dhcpSetCmd.Flags().StringVarP(&dhcpConfigFile, "file", "f", "", "DHCP configuration in json")
	_ = dhcpSetCmd.MarkFlagRequired("file")

	dhcpCmd.AddCommand(dhcpGetCmd)
	dhcpCmd.AddCommand(dhcpSetCmd)
	rootCmd.AddCommand(dhcpCmd)
}
