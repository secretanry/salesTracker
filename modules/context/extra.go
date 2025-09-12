package context

import (
	"github.com/wb-go/wbf/ginext"

	"base/structs"
)

type ApiContext struct {
	*ginext.Context
}

func (ctx *ApiContext) ApiError(code int, message string) {
	ctx.JSON(code, structs.ApiError{
		Message: message,
	})
}
