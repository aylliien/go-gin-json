package main

import (
	"github.com/gin-gonic/gin"

	"library/pkg/handlers/routes"
)

func main() {
	r := gin.Default()

	routes.PostTasks(r)
	routes.GetListTasks(r)
	routes.GetTasks(r)
	routes.PutTasks(r)
	routes.PatchTasks(r)
	routes.DeleteTask(r)
	r.Run(":8080")
}
