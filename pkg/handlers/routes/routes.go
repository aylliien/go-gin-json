package routes

import (
	"library/pkg/handlers"

	"github.com/gin-gonic/gin"
)

// sub1
func PostTasks(r *gin.Engine) {
	r.POST("/tasks", handlers.CreateTask)

}

// sub2
func GetListTasks(r *gin.Engine) {
	r.GET("/tasks", handlers.ListTasks)

}

//sub3

func GetTasks(r *gin.Engine) {
	r.GET("/tasks/:id", handlers.GetTasks)
}

//sub 4

func PutTasks(r *gin.Engine) {
	r.PUT("/tasks/:id", handlers.ReplaceTasks)
}

//SUB 5

func PatchTasks(r *gin.Engine) {
	r.PATCH("/tasks/:id", handlers.PatchTasks)
}

//sub 6

func DeleteTask(r *gin.Engine) {
	r.DELETE("/tasks/:id", handlers.DeleteTask)
}
