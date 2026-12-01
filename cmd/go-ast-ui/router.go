package main

import (
	"embed"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"xtools/internal/webui"
)

//go:embed public
var publicFS embed.FS

// router 组装全部路由：/ 与 /static/ 服务工具 public 目录下的前端文件，
// /webui/ 服务公共资源（见 webui.Register），/api 是唯一的接口；
// 未映射到这些路径的请求由 gin 兜底返回 404。
func router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())

	// 静态资源
	webui.Register(r, publicFS)

	// api 接口
	r.POST("/api/parse", apiHandler(handleParse))

	return r
}

// Envelope api 接口标准输出信封结构
type Envelope[T any] struct {
	Ok      bool   `json:"ok"`
	Message string `json:"message"`
	Data    *T     `json:"data"`
}

// api 解析请求中的 Go 代码并返回 AST：参数校验失败返回 400；
// 代码解析失败不算请求错误，仍返回 200 并在 Error 中说明原因。
func apiHandler[I, O any](h func(I) (*O, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input I
		var output Envelope[O]

		if err := c.ShouldBindJSON(&input); err != nil {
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
