package handlers

import (
	Task "library/internal/modules"
)

// sub 1
var Tasks = []Task.Task{}
var NewId int

type patchTaskInput struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

type ReplaceTaskInput struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}
