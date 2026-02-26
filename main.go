package main

import (
	"gin-project/routers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	routers.MainRouter(r)
	r.Run()
}
