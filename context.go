package fly

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Z map[string]any

var _ context.Context = (*Context)(nil)

const abortIndex int8 = math.MaxInt8 / 2

var defaultUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type Context struct {
	Writer     http.ResponseWriter
	Req        *http.Request
	Path       string
	Method     string
	StatusCode int
	engine     *Engine

	handles []HandleFunc
	index   int8
	Params  map[string]string
	Keys    map[string]any
	mu      sync.RWMutex
}

// Deadline 返回请求是否设置了超时时间
func (c *Context) Deadline() (deadline time.Time, ok bool) {
	return c.Req.Context().Deadline()
}

func (c *Context) Done() <-chan struct{} {
	return c.Req.Context().Done()
}

// Err 返回 Context 被取消的原因
func (c *Context) Err() error {
	return c.Req.Context().Err()
}

// Value 实现了标准库的取值接口
func (c *Context) Value(key any) any {
	// 先看字典里有没有
	if keyAsString, ok := key.(string); ok {
		if val, exists := c.Get(keyAsString); exists {
			return val
		}
	}
	// 如果没有，去 HTTP Request Context 里找
	return c.Req.Context().Value(key)
}

func (c *Context) Reset(w http.ResponseWriter, req *http.Request) {
	c.Writer = w
	c.Req = req
	c.Path = req.URL.Path
	c.Method = req.Method
	c.StatusCode = http.StatusOK
	c.index = -1
	c.handles = c.handles[:0]
	c.Params = nil
	c.mu.Lock()
	if c.Keys != nil {
		clear(c.Keys)
	}
	c.mu.Unlock()
}

func (c *Context) UpgradeToWS(upgrader *websocket.Upgrader, responseHeader http.Header) (*websocket.Conn, error) {
	if upgrader == nil {
		upgrader = &defaultUpgrader
	}
	conn, err := upgrader.Upgrade(c.Writer, c.Req, responseHeader)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

// FormFile 接收前端上传的单个文件
func (c *Context) FormFile(name string) (*multipart.FileHeader, error) {
	// 限制内存最大使用为32mb
	if err := c.Req.ParseMultipartForm(32 << 20); err != nil {
		return nil, err
	}
	_, header, err := c.Req.FormFile(name)
	if err != nil {
		return nil, err
	}
	return header, nil
}

// SaveUploadedFile 直接将上传的文件保存到服务器本地磁盘
func (c *Context) SaveUploadedFile(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, src)
	return err
}

func (c *Context) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Keys == nil {
		c.Keys = make(map[string]any)
	}
	c.Keys[key] = value
}

func (c *Context) Get(key string) (value any, exists bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Keys != nil {
		value, exists = c.Keys[key]
	}
	return
}

func (c *Context) MustGet(key string) any {
	if value, exists := c.Get(key); exists {
		return value
	}
	panic("Key \"" + key + "\" does not exist in context")
}

func (c *Context) Next() error {
	c.index++
	s := int8(len(c.handles))
	for ; c.index < s; c.index++ {
		if err := c.handles[c.index](c); err != nil {
			return err
		}
	}
	return nil
}

func (c *Context) Copy() *Context {
	cp := &Context{
		Path:    c.Path,
		Method:  c.Method,
		Writer:  nil,
		Req:     c.Req,
		index:   c.index,
		handles: nil,
		Params:  make(map[string]string),
	}
	for k, v := range c.Params {
		cp.Params[k] = v
	}
	c.mu.RLock()
	for k, v := range c.Keys {
		cp.Keys[k] = v
	}
	c.mu.RUnlock()

	return cp
}

func (c *Context) Query(key string) string {
	return c.Req.URL.Query().Get(key)
}
func (c *Context) DefaultQuery(key, defaultValue string) string {
	if values, ok := c.Req.URL.Query()[key]; ok && len(values) > 0 {
		return values[0]
	}
	return defaultValue
}

func (c *Context) PostForm(key string) string {
	if err := c.Req.ParseForm(); err != nil {
		return ""
	}
	return c.Req.FormValue(key)
}

// DefaultPostForm 获取表单数据，带默认值
func (c *Context) DefaultPostForm(key, defaultVal string) string {
	if err := c.Req.ParseForm(); err != nil {
		return defaultVal
	}
	if values, ok := c.Req.PostForm[key]; ok && len(values) > 0 {
		return values[0]
	}
	return defaultVal
}

func (c *Context) BindJSON(obj any) error {
	if c.Req.Body == nil {
		return errors.New("request body is empty")
	}
	decoder := json.NewDecoder(c.Req.Body)
	//decoder.DisallowUnknownFields()
	return decoder.Decode(obj)
}

// BindValidJSON 绑定并校验
func (c *Context) BindValidJSON(obj any) error {
	if err := json.NewDecoder(c.Req.Body).Decode(obj); err != nil {
		return err
	}
	if err := Validator.Struct(obj); err != nil {
		return err
	}
	return nil
}

func (c *Context) SSEvent(eventName string, data string) error {
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	payload := ""
	if eventName != "" {
		payload += "event: " + eventName + "\n"
	}
	payload += "data: " + data + "\n\n"
	if _, err := c.Writer.Write([]byte(payload)); err != nil {
		return err
	}
	if flusher, ok := c.Writer.(http.Flusher); ok {
		flusher.Flush()
	}

	return nil
}

func (c *Context) Abort() {
	c.index = abortIndex
}
func (c *Context) Fail(code int, err string) {
	c.Abort()
}

func (c *Context) Param(key string) string {
	value, _ := c.Params[key]
	return value
}

func (c *Context) Status(code int) {
	c.StatusCode = code
	c.Writer.WriteHeader(code)
}

func (c *Context) SetHeader(key, value string) {
	c.Writer.Header().Set(key, value)
}

func (c *Context) String(code int, format string, values ...any) {
	c.SetHeader("Content-Type", "text/plain; charset=utf-8")
	c.Status(code)
	c.Writer.Write([]byte(fmt.Sprintf(format, values...)))
}

func (c *Context) JSON(code int, obj any) {
	c.SetHeader("Content-Type", "application/json; charset=utf-8")
	c.Status(code)
	encoder := json.NewEncoder(c.Writer)
	if err := encoder.Encode(obj); err != nil {
		http.Error(c.Writer, err.Error(), 500)
	}
}

func (c *Context) HTML(code int, name string, data any) {
	c.SetHeader("Content-Type", "text/html; charset=utf-8")
	c.Status(code)
	if err := c.engine.htmlTemplate.ExecuteTemplate(c.Writer, name, data); err != nil {
		c.engine.ErrorHandler(err, c)
	}
}

func (c *Context) SetCookie(name, value string, maxAge int, path, domain string, secure, httpOnly bool) {
	if path == "" {
		path = "/"
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     path,
		Domain:   domain,
		Secure:   secure,
		HttpOnly: httpOnly,
	})
}

// Cookie 获取指定的 Cookie 值
func (c *Context) Cookie(name string) (string, error) {
	cookie, err := c.Req.Cookie(name)
	if err != nil {
		return "", err
	}
	return cookie.Value, nil
}

// Redirect 路由重定向
func (c *Context) Redirect(code int, location string) {
	http.Redirect(c.Writer, c.Req, location, code)
}

// FileAttachment 提供文件下载功能，并强制浏览器弹出下载框
func (c *Context) FileAttachment(filepath, filename string) {
	// 设置强制下载的 Header
	c.Writer.Header().Set("Content-Disposition", "attachment; filename="+filename)
	http.ServeFile(c.Writer, c.Req, filepath)
}

// File 直接在浏览器中预览文件
func (c *Context) File(filepath string) {
	http.ServeFile(c.Writer, c.Req, filepath)
}

func (c *Context) Negotiate(code int, data any) error {
	accept := c.Req.Header.Get("Accept")
	switch {
	case strings.Contains(accept, "application/xml"):
		c.Writer.Header().Set("Content-Type", "application/xml; charset=utf-8")
		c.Status(code)
		bytes, err := xml.Marshal(data)
		if err != nil {
			return err
		}
		c.Writer.Write(bytes)
		return nil
	default:
		c.JSON(code, data)
		return nil
	}
}
