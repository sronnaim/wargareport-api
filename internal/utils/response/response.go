package response

import "github.com/gin-gonic/gin"

type Response struct {
	Success bool   `json:"success"`
	Msg     string `json:"message"`
	Data    any    `json:"data"`
}

func RespondWithData(ctx *gin.Context, code int, msg string, data any) {
	ctx.JSON(code, Response{
		Success: true,
		Msg:     msg,
		Data:    data,
	})
}

func AbortWithError(ctx *gin.Context, code int, msg string) {
	ctx.AbortWithStatusJSON(code, Response{
		Msg: msg,
	})
}
