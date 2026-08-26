package api

import (
	routes "octara-maps-proxy/internal/api/routes"
	"octara-maps-proxy/internal/config"
	"octara-maps-proxy/internal/db"

	_ "octara-maps-proxy/internal/api/routes/data/transit/stop"
	_ "octara-maps-proxy/internal/api/routes/data/transit/trip"
	_ "octara-maps-proxy/internal/api/routes/data/traffic"
	_ "octara-maps-proxy/internal/api/routes/navigation/transit"
	_ "octara-maps-proxy/internal/api/routes/navigation/traffic"
	_ "octara-maps-proxy/internal/api/routes/navigation/route"
	_ "octara-maps-proxy/internal/api/routes/ping"
	_ "octara-maps-proxy/internal/api/routes/tiles/transit"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg config.Env, DB *db.DB) *gin.Engine {
	r := gin.Default()

	r.Use(cors.Default())

	baseGroup := r.Group("/")
	{
		baseGroup.Use(func(c *gin.Context) {
			c.Set("config", cfg)
			c.Set("db", DB)
			c.Next()
		})

		for _, route := range routes.Registry {
			baseGroup.Handle(route.Method, route.Path, route.Handler)
		}
	}

	return r
}
