package cmd

import (
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ngnt",
		Short: "nginx Network topology",
		Long:  "display nginx network topology in console or api",
	}
	cmd.PersistentFlags().StringP("config", "c", "/etc/nginx/nginx.conf", "nginx config path")
	cmd.PersistentFlags().BoolP("sort-by-location", "l", false, "sort nginx config by location")
	cmd.PersistentFlags().BoolP("sort-by-proxypass", "p", false, "sort nginx config by proxypass")
	cmd.AddCommand(NewDisplayCmd())
	cmd.AddCommand(NewAgentCmd())
	return cmd
}
