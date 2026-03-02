package main

import (
	"fmt"
	"os"
	"strconv"

	"task-cli/storage"
	"task-cli/task"
)

func main() {

	// Load tasks from file
	tasks, err := storage.LoadFromFile("tasks.json")
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	// Initialize service with loaded tasks
	service := task.NewTaskService(tasks)

	// Check command
	if len(os.Args) < 2 {
		fmt.Println("Usage: add | list | complete | delete")
		return
	}

	command := os.Args[1]

	switch command {

	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task title")
			return
		}

		title := os.Args[2]
		newTask := service.AddTask(title)

		err := storage.SaveToFile("tasks.json", service.GetTasks())
		if err != nil {
			fmt.Println("Error saving task:", err)
			return
		}

		fmt.Println("Added task:", newTask)

	case "list":
		tasks := service.GetTasks()
		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return
		}

		for _, t := range tasks {
			fmt.Printf("ID: %d | Title: %s | Completed: %v\n",
				t.ID, t.Title, t.Completed)
		}

	case "complete":
		if len(os.Args) < 3 {
			fmt.Println("Provide task ID")
			return
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid ID")
			return
		}

		ok := service.CompleteTask(id)
		if ok {
			storage.SaveToFile("tasks.json", service.GetTasks())
			fmt.Println("Task marked complete")
		} else {
			fmt.Println("Task not found")
		}

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Provide task ID")
			return
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid ID")
			return
		}

		ok := service.DeleteTask(id)
		if ok {
			storage.SaveToFile("tasks.json", service.GetTasks())
			fmt.Println("Task deleted")
		} else {
			fmt.Println("Task not found")
		}

	default:
		fmt.Println("Unknown command")
	}
}