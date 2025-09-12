package routing

import (
	"net/http"
	"strings"

	"github.com/wb-go/wbf/ginext"

	"base/modules/context"
)

type HandlerFunc func(*context.ApiContext)

type Route struct {
	E               *ginext.Engine
	currPathPrefix  string
	currMiddlewares []HandlerFunc
}

func NewRoute(e *ginext.Engine) *Route {
	return &Route{
		E:               e,
		currMiddlewares: make([]HandlerFunc, 0, 8),
	}
}

func (r *Route) Use(middleware HandlerFunc) {
	r.currMiddlewares = append(r.currMiddlewares, middleware)
}

func (r *Route) Group(path string, group func(), m ...HandlerFunc) {
	prevPath := r.currPathPrefix
	prevMiddlewares := r.currMiddlewares
	r.currPathPrefix = strings.TrimSuffix(r.currPathPrefix, "/") + "/" + path
	r.currMiddlewares = append(r.currMiddlewares, m...)
	group()
	r.currPathPrefix = prevPath
	r.currMiddlewares = prevMiddlewares
}

func (r *Route) Get(path string, h ...HandlerFunc) {
	group := r.processMiddlewares(path, append(h[:len(h)-1]))
	group.GET("", convertHandler(h[len(h)-1]))
}

func (r *Route) Post(path string, h ...HandlerFunc) {
	group := r.processMiddlewares(path, h[:len(h)-1])
	group.POST("", convertHandler(h[len(h)-1]))
}

func (r *Route) Put(path string, h ...HandlerFunc) {
	group := r.processMiddlewares(path, h[:len(h)-1])
	group.PUT("", convertHandler(h[len(h)-1]))
}

func (r *Route) Delete(path string, h ...HandlerFunc) {
	group := r.processMiddlewares(path, h[:len(h)-1])
	group.DELETE("", convertHandler(h[len(h)-1]))
}

func (r *Route) Patch(path string, h ...HandlerFunc) {
	group := r.processMiddlewares(path, h[:len(h)-1])
	group.PATCH("", convertHandler(h[len(h)-1]))
}

func (r *Route) processMiddlewares(path string, middlewares []HandlerFunc) *ginext.RouterGroup {
	group := r.E.Group(strings.TrimSuffix(r.currPathPrefix, "/") + "/" + path)
	for _, middleware := range append(middlewares, r.currMiddlewares...) {
		group.Use(convertHandler(middleware))
	}
	return group
}

func (r *Route) Clear() {
	r.currPathPrefix = ""
	r.currMiddlewares = r.currMiddlewares[:0]
}

func getApiContext(c *ginext.Context) *context.ApiContext {
	return c.MustGet("ApiContext").(*context.ApiContext)
}

func convertHandler(handler func(*context.ApiContext)) ginext.HandlerFunc {
	return func(c *ginext.Context) {
		ctx := getApiContext(c)
		handler(ctx)
	}
}

func wrapHttp(handlerFunc http.HandlerFunc) HandlerFunc {
	return func(ctx *context.ApiContext) {
		handlerFunc.ServeHTTP(ctx.Writer, ctx.Request)
	}
}
