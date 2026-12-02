package cmd

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/cybozu-go/sabakan/v3"
	"github.com/cybozu-go/sabakan/v3/client"
)

var (
	flagServer    string
	flagTLSServer string
	flagInsecure  bool
	httpApi       *client.Client
	httpsApi      *client.Client
)

const (
	// ExitSuccess represents no error.
	ExitSuccess = 0
	// ExitFailure represents general error.
	ExitFailure = 1
	// ExitUsageError represents bad usage of command.
	ExitUsageError = 2
	// ExitResponse4xx represents HTTP status 4xx.
	ExitResponse4xx = 4
	// ExitResponse5xx represents HTTP status 5xx.
	ExitResponse5xx = 5
	// ExitNotFound represents HTTP status 404.
	ExitNotFound = 14
	// ExitConflicted represents HTTP status 409.
	ExitConflicted = 19
)

// dummyRunFunc is used for subcommands which need not have Run or RunE.
func dummyRunFunc(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}
	return fmt.Errorf("unknown command %q for %q\n\nRun '%s --help' for usage", args[0], cmd.CommandPath(), cmd.CommandPath())
}

// isInvalidUsage is used to check for subcommand errors.
func isInvalidUsage(err error) bool {
	// "spf13/cobra" may return "unknown command" errors, so checking by a forward match of the error message.
	// ref: https://github.com/spf13/cobra/blob/v1.1.1/args.go#L22
	return strings.HasPrefix(err.Error(), "unknown command ")
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "sabactl",
	Short:   "command-line interface to control sabakan",
	Long:    `sabactl is a command-line interface to control sabakan.`,
	Version: sabakan.Version,

	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// without this, each subcommand's RunE would display usage text.
		cmd.SilenceUsage = true

		var err error
		httpApi, err = client.NewClient(flagServer, &http.Client{})
		if err != nil {
			return err
		}
		httpsApi, err = client.NewClient(flagTLSServer, &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: flagInsecure,
				},
			},
		})
		if err != nil {
			return err
		}

		return nil
	},
}

// Execute executes sabactl
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := rootCmd.ExecuteContext(ctx)
	stop()
	if err == nil {
		return
	}

	var code int
	switch {
	case client.IsNotFound(err):
		code = ExitNotFound
	case client.IsConflict(err):
		code = ExitConflicted
	case client.Is4xx(err):
		code = ExitResponse4xx
	case client.Is5xx(err):
		code = ExitResponse5xx
	case isInvalidUsage(err):
		code = ExitUsageError
	default:
		code = ExitFailure
	}
	os.Exit(code)
}

// envOrDefault returns the value of the environment variable key, or def if it is unset or empty.
func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagServer, "server", envOrDefault("SABACTL_SERVER", "http://localhost:10080"), "URL of sabakan server (env: SABACTL_SERVER)")
	rootCmd.PersistentFlags().StringVar(&flagTLSServer, "tls-server", envOrDefault("SABACTL_TLS_SERVER", "https://localhost:10443"), "URL of sabakan TLS server (env: SABACTL_TLS_SERVER)")
	rootCmd.PersistentFlags().BoolVar(&flagInsecure, "insecure", false, "Disable TLS verification")
}
