package tasks

import (
	"fmt"
	"os"
	"time"
)

const tasksFilename = "tasks.json"

type Tasks struct {
	Id 			string		`json:"id"`
	Description string		`json:"description"`
	Status 		string		`json:"status"`
	CreatedAt 	time.Time	`json:"createdAt"`
	UpdatedAt 	time.Time	`json:"updatedAt"`
}

func ReadTasks() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(wd)
}