package handlers

import (
	Task "library/internal/modules"
	"net/http"

	"strconv"

	"github.com/gin-gonic/gin"
)

// sub 1
func CreateTask(c *gin.Context) {
	var NewTask Task.Task

	if err := c.ShouldBindJSON(&NewTask); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if NewTask.Title == "" {
		c.IndentedJSON(400, gin.H{"error": "Пустая строка"})
		return
	}

	NewId++

	NewTask.Id = NewId
	NewTask.Done = false

	Tasks = append(Tasks, NewTask)

	c.IndentedJSON(http.StatusCreated, NewTask)

}

//sub2

func ListTasks(c *gin.Context) {
	done := c.Query("done")

	if done != "" && done != "true" && done != "false" {
		c.JSON(400, gin.H{"error": "error"})
		return
	}

	result := []Task.Task{}
	for _, v := range Tasks {
		if done == "" {
			result = append(result, v)
		} else {
			if strconv.FormatBool(v.Done) == done {
				result = append(result, v)
			}
		}
	}

	c.IndentedJSON(200, result)

}

//sub 3

func GetTasks(c *gin.Context) {
	taskid, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.IndentedJSON(400, gin.H{"error": "Некорректный id"})
		return
	}

	for i := range Tasks {
		if Tasks[i].Id == taskid {
			c.IndentedJSON(200, Tasks[i])
			return
		}
	}
	c.IndentedJSON(404, gin.H{"error": "Задачи нет"})
}

//sub 4

func ReplaceTasks(c *gin.Context) {
	taskid, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.IndentedJSON(400, gin.H{"error": "Некорректный id"})
		return
	}
	var input ReplaceTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.IndentedJSON(400, gin.H{"error": err.Error()})
		return
	}
	if input.Title == nil || input.Done == nil {
		c.IndentedJSON(400, gin.H{"error": "title и done обязательны"})
		return
	}
	if *input.Title == "" {
		c.IndentedJSON(400, gin.H{"error": "Пустое название"})
		return
	}

	for i, v := range Tasks {
		if v.Id == taskid {
			Tasks[i].Title = *input.Title
			Tasks[i].Done = *input.Done
			c.IndentedJSON(200, Tasks[i])
			return
		}
	}
	c.IndentedJSON(404, gin.H{"error": "Задачи нет"})

}

//sub 5

func PatchTasks(c *gin.Context) {
	taskid, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.IndentedJSON(400, gin.H{"error": "Неправильный id"})
		return
	}

	var input patchTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.IndentedJSON(400, gin.H{"error": err.Error()})
		return
	}

	if input.Title == nil && input.Done == nil {
		c.IndentedJSON(400, gin.H{"error": "Нет полей для изменения"})
		return
	}

	if input.Title != nil && *input.Title == "" {
		c.IndentedJSON(400, gin.H{"error": "Пустое название"})
		return
	}

	for i := range Tasks {
		if Tasks[i].Id == taskid {
			if input.Title != nil {
				Tasks[i].Title = *input.Title
			}
			if input.Done != nil {
				Tasks[i].Done = *input.Done
			}
			c.IndentedJSON(200, Tasks[i])
			return
		}
	}

	c.IndentedJSON(404, gin.H{"error": "error"})

}

//sub 6

func DeleteTask(c *gin.Context) {
	taskid, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.IndentedJSON(400, gin.H{"error": "Некорректный id"})
		return
	}

	for i := range Tasks {
		if Tasks[i].Id == taskid {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			c.IndentedJSON(200, gin.H{"deleted": true})
			return
		}
	}
	c.IndentedJSON(404, gin.H{"error": "Не найдено"})
}
