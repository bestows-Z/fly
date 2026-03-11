package fly

import (
	"net/http"
	"path"
	"strings"
)

type HandleFunc func(ctx *Context) error

var anyMethods = []string{
	http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
	http.MethodHead, http.MethodOptions, http.MethodDelete, http.MethodConnect,
	http.MethodTrace,
}

type RouterGroup struct {
	prefix      string
	middlewares []HandleFunc
	engine      *Engine
}

func (g *RouterGroup) Group(prefix string) *RouterGroup {
	engine := g.engine
	newGroup := &RouterGroup{
		prefix: g.prefix + prefix,
		engine: engine,
	}
	engine.groups = append(engine.groups, newGroup)
	return newGroup
}

func (g *RouterGroup) Use(middlewares ...HandleFunc) {
	g.middlewares = append(g.middlewares, middlewares...)
}

// addRoute 合并组前缀，并将路由真正注册到 Engine 的 router 树中
func (g *RouterGroup) addRoute(method string, comp string, handler HandleFunc) {
	// 组装完整的路由路径，比如 "/api" + "/v1" + "/user"
	pattern := g.prefix + comp
	// 真正的注册动作依然交由底层的树来完成
	g.engine.router.addRoute(method, pattern, handler)
	g.engine.allRoutes = append(g.engine.allRoutes, RouteInfo{
		Method: method,
		Path:   pattern,
	})
}

func (g *RouterGroup) GET(pattern string, handler HandleFunc) {
	g.addRoute("GET", pattern, handler)
}
func (g *RouterGroup) POST(pattern string, handler HandleFunc) {
	g.addRoute("POST", pattern, handler)
}

func (g *RouterGroup) PUT(pattern string, handler HandleFunc) {
	g.addRoute(http.MethodPut, pattern, handler)
}
func (g *RouterGroup) DELETE(pattern string, handler HandleFunc) {
	g.addRoute(http.MethodDelete, pattern, handler)
}
func (g *RouterGroup) PATCH(pattern string, handler HandleFunc) {
	g.addRoute(http.MethodPatch, pattern, handler)
}
func (g *RouterGroup) OPTIONS(pattern string, handler HandleFunc) {
	g.addRoute(http.MethodOptions, pattern, handler)
}
func (g *RouterGroup) HEAD(pattern string, handler HandleFunc) {
	g.addRoute(http.MethodHead, pattern, handler)
}
func (g *RouterGroup) Any(pattern string, handler HandleFunc) {
	for _, method := range anyMethods {
		g.addRoute(method, pattern, handler)
	}
}

// Static 暴露本地目录为静态文件服务
// relativePath: 访问的路由前缀，比如 "/assets"
// root: 服务器上的真实文件夹路径，比如 "./static"
func (g *RouterGroup) Static(relativePath string, root string) {
	pattern := path.Join(relativePath, "/*filepath")
	fileServer := http.StripPrefix(g.prefix+relativePath, http.FileServer(http.Dir(root)))
	g.GET(pattern, func(c *Context) error {
		file := c.Param("filepath")
		if strings.Contains(file, "..") {
			c.String(http.StatusForbidden, "禁止访问")
			return nil
		}
		fileServer.ServeHTTP(c.Writer, c.Req)
		return nil
	})
}
