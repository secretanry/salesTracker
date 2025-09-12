package routing

import (
	"github.com/wb-go/wbf/ginext"

	"base/routing/middlewares"
)

func Mount(e *ginext.Engine) {
	e.Use(middlewares.ApiContextMiddleware())

	e.Static("/static", "./static")
	e.GET("/", func(c *ginext.Context) {
		c.Redirect(301, "/static/index.html")
	})

	r := NewRoute(e)
	r.Use(middlewares.MonitoringMiddleware())
	mountSystemRoutes(r)
	mountTransactionRoutes(r)
}
