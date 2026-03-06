package fly

import (
	"bytes"
	"fmt"
	"net/http"
	"testing"
)

type TestReq struct {
	Age int `json:"age" validate:"gte=18"`
}

func TestFlyValidator(t *testing.T) {
	app := NewDefault()
	app.POST("/test-age", func(c *Context) error {
		var req TestReq
		if err := c.BindValidJSON(&req); err != nil {
			return err
		}
		c.String(200, "success")
		return nil
	})
	jsonStr := []byte(`{"age": 12}`)
	req, _ := http.NewRequest("POST", "/test-age", bytes.NewBuffer(jsonStr))
	req.Header.Set("Content-Type", "application/json")
	resp := app.ServeHTTPTest(req)
	if resp.Code != 500 { // Validator 校验失败会抛出 err，被全局 ErrorHandler 捕获变为 500
		t.Fatalf("期望被 Validator 拦截并返回 500，却返回了 %d", resp.Code)
	}

	fmt.Println("✅ 内存测试通过！拦截详情:", resp.Body.String())
}

func TestFly404(t *testing.T) {
	app := New()

	req, _ := http.NewRequest("GET", "/not-exist-path", nil)
	resp := app.ServeHTTPTest(req)

	if resp.Code != 404 {
		t.Fatalf("期望 404 NOT FOUND，却返回了 %d", resp.Code)
	}
	fmt.Println("✅ 404 路由测试通过！")
}
