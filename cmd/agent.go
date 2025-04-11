package cmd

import (
	crossplane "github.com/nginxinc/nginx-go-crossplane"
	"github.com/spf13/cobra"
	"nginx-config-parse/src/output"
	"nginx-config-parse/src/util"
)

func NewAgentCmd() *cobra.Command {
	// Add sub commands here
	agentCmd := &cobra.Command{
		Use:   "agent",
		Short: "run as agent",
		Run: func(cmd *cobra.Command, args []string) {
			var configFilePath = "/etc/nginx/nginx.conf"
			if cmd.Flags().Changed("config") {
				configFilePath = cmd.Flag("config").Value.String()
			}
			util.Logger.Debugf("config file path: %v", configFilePath)
			config, err := crossplane.Parse(configFilePath, &crossplane.ParseOptions{})
			if err != nil {
				util.Logger.Fatalf("Error parsing Nginx config file: %v", err)
			}
			output.Restful(config)
		},
	}
	return agentCmd
}
