package cmd

import (
	"nginx-config-parse/src/output"
	"nginx-config-parse/src/util"
	"strconv"

	crossplane "github.com/nginxinc/nginx-go-crossplane"
	"github.com/spf13/cobra"
)

func NewDisplayCmd() *cobra.Command {
	// Add sub commands here
	displayCmd := &cobra.Command{
		Use:   "display",
		Short: "display nginx network topology in the console",
		Run: func(cmd *cobra.Command, args []string) {
			var configFilePath = "/etc/nginx/nginx.conf"
			var sortFlag = 0
			if cmd.Flags().Changed("config") {
				configFilePath = cmd.Flag("config").Value.String()
			}
			sortByLocation, _ := strconv.ParseBool(cmd.Flag("sort-by-location").Value.String())
			sortByProxyPass, _ := strconv.ParseBool(cmd.Flag("sort-by-proxypass").Value.String())
			if sortByLocation {
				sortFlag += 1
			}
			if sortByProxyPass {
				sortFlag += 2
			}
			util.Logger.Debugf("config file path: %v", configFilePath)
			config, err := crossplane.Parse(configFilePath, &crossplane.ParseOptions{})
			if err != nil {
				util.Logger.Fatalf("Error parsing Nginx config file: %v", err)
			}
			output.ConsolePrint(config, sortFlag)
		},
	}
	//displayCmd.Flags().StringP("config", "c", "/etc/nginx/nginx.conf", "nginx config path")
	return displayCmd
}
