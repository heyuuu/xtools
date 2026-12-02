package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"xtools/internal/webui"
)

//go:embed public
var publicFS embed.FS

// router 组装全部路由：/webui/ 服务公共资源，/api/parse 是接口；
// 其余路径由 registerStatic 在 public 目录下按同路径查找静态文件，找不到返回 404。
func router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())

	// 静态资源
	registerStatic(r)

	// api 接口
	r.POST("/api/parse", apiHandler(handleParse))

	return r
}

// registerStatic 注册静态资源路由：/webui/ 服务公共 vendor 与设计系统；
// 其余未匹配路由的请求在工具的 public 目录下按同路径查找文件（/ 即 index.html），
// 找到即返回，找不到 404。public 下可任意新增子目录，仅 /api 前缀保留给接口。
func registerStatic(r *gin.Engine) {
	r.StaticFS(webui.Prefix, http.FS(webui.FS))

	// //go:embed public 的根目录下还有一层 public/，剥掉使 URL 路径与 public/ 内部一致
	root, err := fs.Sub(publicFS, "public")
	if err != nil {
		log.Fatal(err)
	}

	public := http.FileServer(http.FS(root))
	r.NoRoute(func(c *gin.Context) {
		// /api 前缀保留给接口，即使 public 下存在同名文件也不作为静态资源返回
		if p := c.Request.URL.Path; p == "/api" || strings.HasPrefix(p, "/api/") {
			http.NotFound(c.Writer, c.Request)
			return
		}
		public.ServeHTTP(c.Writer, c.Request)
	})
}

// Envelope api 接口标准输出信封结构
type Envelope[T any] struct {
	Ok      bool   `json:"ok"`
	Message string `json:"message"`
	Data    *T     `json:"data"`
}

// apiHandler 把 func(输入) (*输出, error) 适配为 JSON 接口：
// 参数绑定/校验失败返回 400，业务错误返回 200 并以 ok=false + message 说明。
func apiHandler[I, O any](h func(I) (*O, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input I
		var output Envelope[O]

		if err := c.ShouldBind(&input); err != nil {
			output = Envelope[O]{Ok: false, Message: validationMessage(err)}
			c.JSON(http.StatusBadRequest, output)
			return
		}

		if data, err := h(input); err == nil {
			output = Envelope[O]{Ok: true, Data: data}
		} else {
			output = Envelope[O]{Ok: false, Message: err.Error()}
		}
		c.JSON(http.StatusOK, output)
	}
}

// validationMessage 把参数绑定错误转为面向用户的提示：
// 校验失败时形如「参数 input 不能为空」，其余（如格式错误）原样返回。
func validationMessage(err error) string {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return err.Error()
	}
	parts := make([]string, 0, len(verrs))
	for _, ve := range verrs {
		if ve.Tag() == "required" {
			parts = append(parts, fmt.Sprintf("参数 %s 不能为空", strings.ToLower(ve.Field())))
			continue
		}
		parts = append(parts, fmt.Sprintf("参数 %s 未通过 %s 校验", strings.ToLower(ve.Field()), ve.Tag()))
	}
	return strings.Join(parts, "；")
}
