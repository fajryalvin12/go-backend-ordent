package routers

import (
	"github.com/gin-gonic/gin"
)

func MainRouter(r *gin.Engine) {
	AuthRouter(r.Group("/auth"))
}
