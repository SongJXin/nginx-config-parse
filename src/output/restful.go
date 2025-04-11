package output

import (
	"github.com/gin-gonic/gin"
	crossplane "github.com/nginxinc/nginx-go-crossplane"
	"nginx-config-parse/src/parse"
)

func Restful(config *crossplane.Payload) {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	r.GET("/nginx-config", func(c *gin.Context) {
		serverConfigs, upstreamConfigs := parse.Parse(config)
		nginxConfig := map[string]interface{}{
			"server_configs":   serverConfigs,
			"upstream_configs": upstreamConfigs,
		}
		c.JSON(200, nginxConfig)
	})
	r.GET("/proxy", func(c *gin.Context) {
		serverConfigs, _ := parse.Parse(config)
		c.JSON(200, serverConfigs)
	})
	r.GET("/upstream", func(c *gin.Context) {
		_, upstreamConfigs := parse.Parse(config)
		c.JSON(200, upstreamConfigs)
	})
	r.Run()
}
