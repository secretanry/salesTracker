package middlewares

import (
	"github.com/wb-go/wbf/ginext"

	"base/modules/context"
)

func ApiContextMiddleware() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		c.Set("ApiContext", &context.ApiContext{Context: c})
		c.Next()
	}
}
