package v1

import "github.com/gin-gonic/gin"

const (
	CursorDelimiter = "_"
)

type chainIDMap map[int]string

var chainIDToChain = chainIDMap{
	1:        "eth",
	10:       "optimism",
	11155111: "sepolia",
	90102:    "roothash",
}

// Response 是标准响应结构体
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// Success 返回成功响应
func Success(data interface{}) Response {
	return Response{
		Code: 0,
		Msg:  "ok",
		Data: data,
	}
}

// Fail 返回失败响应
func Fail(msg string) Response {
	return Response{
		Code: 1,
		Msg:  msg,
	}
}

// JSON 快捷方法，可直接用于 gin.Context
func JSON(c *gin.Context, code int, msg string, data interface{}) {
	c.JSON(200, Response{
		Code: code,
		Msg:  msg,
		Data: data,
	})
}
