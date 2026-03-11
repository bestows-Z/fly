package fly

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	Version = "1.0.1"
	banner  = `
    ____ __    __  __
   / __/ / /   / / / /
  / /_  / /   / /_/ / 
 / __/ / /___ \__, /  
/_/   /_____//____/   
`
)

type Engine struct {
	*RouterGroup
	groups       []*RouterGroup
	router       *router
	contextPool  sync.Pool
	ErrorHandler func(error, *Context)
	Logger       Logger
	allRoutes    []RouteInfo
	htmlTemplate *template.Template
	noRoute      []HandleFunc
	noMethod     []HandleFunc
}

func (e *Engine) LoadHTMLGlob(pattern string) {
	e.htmlTemplate = template.Must(template.ParseGlob(pattern))
	e.Logger.Info("Loaded HTML Template %s", pattern)
}

func (e *Engine) Use(middleware ...HandleFunc) {
	e.middlewares = append(e.middlewares, middleware...)
}

func New() *Engine {
	engine := &Engine{
		router: newRouter(),
		Logger: newDefaultLogger(),
	}
	engine.RouterGroup = &RouterGroup{engine: engine}
	engine.groups = []*RouterGroup{engine.RouterGroup}
	engine.contextPool.New = func() any {
		return &Context{
			engine: engine,
		}
	}
	engine.ErrorHandler = func(err error, c *Context) {
		engine.Logger.Error("Request Error | Path: %s | Err: %v", c.Path, err)
		c.JSON(500, Z{"code": 500, "error": err.Error()})
	}
	return engine
}

func (e *Engine) SetLogger(l Logger) {
	e.Logger = l
}

// NewDefault 带中间件初始化
// 默认携带Logger和Recovery
// Logger: 统计耗时
// Recovery: 核心组件*/
func NewDefault() *Engine {
	engine := New()

	engine.Use(LoggerMiddleware(), Recovery())
	return engine
}

func (e *Engine) NoRoute(handlers ...HandleFunc) {
	e.noRoute = handlers
}

func (e *Engine) NoMethod(handlers ...HandleFunc) {
	e.noMethod = handlers
}

func (e *Engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	c := e.contextPool.Get().(*Context)
	c.Reset(w, req)
	e.handleRequest(c)
	e.contextPool.Put(c)
}

func (e *Engine) handleRequest(c *Context) {
	//var middlewares []HandleFunc
	for _, group := range e.groups {
		if strings.HasPrefix(c.Path, group.prefix) {
			c.handles = append(c.handles, group.middlewares...)
			//middlewares = append(middlewares, group.middlewares...)
		}
	}
	n, params := e.router.getRoute(c.Method, c.Path)
	if n != nil {
		c.Params = params
		key := c.Method + "-" + n.pattern
		c.handles = append(c.handles, e.router.handlers[key])
	} else {
		allowed := make([]string, 0)
		for m := range e.router.roots {
			if m == c.Method {
				continue
			}
			if routeNode, _ := e.router.getRoute(m, c.Path); routeNode != nil {
				allowed = append(allowed, m)
			}
		}
		if len(allowed) > 0 {
			c.SetHeader("Allow", strings.Join(allowed, ", "))
			if len(e.noMethod) == 0 {
				c.handles = append(c.handles, func(c *Context) error {
					c.String(405, "405 method not allowed")
					return nil
				})
			} else {
				c.handles = append(c.handles, e.noMethod...)
			}
		} else {
			if len(e.noRoute) == 0 {
				c.handles = append(c.handles, func(c *Context) error {
					c.String(404, "404 page not found")
					return nil
				})
			} else {
				c.handles = append(c.handles, e.noRoute...)
			}
		}
	}
	if err := c.Next(); err != nil {
		e.ErrorHandler(err, c)
	}
}

func (e *Engine) Run(addr string) error {
	fmt.Printf("\033[36m%s\033[0m", banner)
	fmt.Printf("\033[32m :: Fly Framework :: \033[0m (v%s) - Author: bestows\n\n", Version)

	e.Logger.Info("Starting Fly Server on PID: %d", os.Getpid())
	e.Logger.Info("Listening and serving HTTP on %s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           e,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	fmt.Println("\033[35m[Fly API Routes]\033[0m")
	fmt.Println("--------------------------------------------------")
	for _, r := range e.allRoutes {
		// 根据 Method 上颜色
		methodColor := "\033[32m" // 默认绿色
		switch r.Method {
		case "POST":
			methodColor = "\033[34m" // 蓝色
		case "PUT":
			methodColor = "\033[33m" // 黄色
		case "DELETE":
			methodColor = "\033[31m" // 红色
		}
		// 格式化输出： GET    /api/v1/user/:id
		fmt.Printf("%s%-7s\033[0m %s\n", methodColor, r.Method, r.Path)
	}
	fmt.Println("--------------------------------------------------")
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	e.Logger.Warn("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("\033[31mServer forced to shutdown:\033[0m", err)
	}
	e.Logger.Info("Server exited properly")
	return nil
}

func (e *Engine) RunHTTP3(addr string, certFile string, keyFile string) error {
	log.Printf("🚀 Fly HTTP/3 Server starting on %s (UDP)\n", addr)
	server := &http.Server{
		Addr:    addr,
		Handler: e,
	}
	err := server.ListenAndServeTLS(certFile, keyFile)
	if err != nil {
		log.Fatalf("HTTP/3 startup failed: %v\n", err)
	}
	return nil
}

func (e *Engine) RunTLS(addr, certFile, keyFile string) error {
	fmt.Printf("\033[36m%s\033[0m", banner)
	e.Logger.Info("Starting Fly Secure Server (HTTPS) on %s", addr)

	srv := &http.Server{Addr: addr, Handler: e}
	go func() {
		// 使用 ListenAndServeTLS 启动
		if err := srv.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("TLS Listen error: %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	e.Logger.Warn("Shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("\033[31mServer forced to shutdown:\033[0m", err)
	}
	e.Logger.Info("Server exited properly")
	return nil
}

func (e *Engine) ServeHTTPTest(req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w
}
