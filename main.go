// task manager CLI tool
// allows you to add, list, check off [done], delete tasks
// tasks saved in
// tasks.json file

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Task represents a todo item.
// In Go, uppercase fields are "exported" (public).
type Task struct {
	ID          int
	Description string
	Done        bool
}

// tasks is a "slice" (a dynamic array).
var tasks []Task

func main() {
	loadTasks()
	// os.Args is a slice of strings containing the command line arguments.
	// os.Args[0] is the program name.
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [add|list|done|delete]")
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task description.")
			return
		}
		description := os.Args[2]
		addTask(description)
		saveTasks()
	case "list":
		listTasks()
	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Please enter a task ID")
			return
		}
		idStr := os.Args[2] // This is the id of task we want to mark done
		id, _ := strconv.Atoi(idStr)
		markDone(id)
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Please enter a task ID to delete")
			return
		}
		idStr := os.Args[2]
		id, _ := strconv.Atoi(idStr)
		deleteTask(id)
	default:
		fmt.Println("Unknown command:", command)
	}
}

func addTask(description string) {
	newTask := Task{
		ID:          len(tasks) + 1,
		Description: description,
		Done:        false,
	}
	tasks = append(tasks, newTask)
	fmt.Printf("Added: %s\n", description)
}

func listTasks() {
	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}
	fmt.Println("ID | Description | Done")
	for _, t := range tasks {
		status := " "
		if t.Done {
			status = "X"
		}
		fmt.Printf("%d [%s] %s  \n", t.ID, status, t.Description)
	}
}

func saveTasks() {
	// 1. Convert our 'tasks' slice into a JSON-formatted byte slice
	// MarshalIndent makes it "pretty" (readable) with spaces
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		fmt.Println("Error encoding tasks: ", err)
		return
	}

	// 2. Write that data to the disk
	//os.WriteFile returns an error
	// 0644 is the standard permission (read/write for owner, read for others)
	err = os.WriteFile("tasks.json", data, 0644)
	if err != nil {
		fmt.Println("Error saving to file: ", err)
		return
	}
}

func loadTasks() {
	// 1. Try to read the file
	data, err := os.ReadFile("tasks.json")
	if err != nil {
		// If the file doesn't exist, it's NOT an error for us.
		// It just means it's the first time running the app!
		return
	}
	// 2. Parse the JSON back into our 'tasks' slice
	// We use &tasks because Unmarshal needs the memory address
	// so it can "reach in" and modify the actual variable.

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Println("Error loading tasks: ", err)
	}
}

func markDone(id int) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			saveTasks()
			fmt.Printf("Task \"%s\" marked as done.\n", tasks[i].Description)
			return
		}
	}
	fmt.Println("Task not found")
}

//  1 tasks = append(tasks[:i], tasks[i+1:]...)
//     tasks[:i] means "from the start up to (but not including) index i".
//     tasks[i+1:] means "from index i+1 to the end".
//     ... (the ellipsis) is the "unpacking" operator. It tells Go to take
//      every item from the second slice and append them one-by-one to the
//      first one.

func deleteTask(id int) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			reorderTasks()
			saveTasks()
			fmt.Printf("Task %d deleted.\n", id)
			return
		}
	}
	fmt.Println("Task not found")
}

func reorderTasks() {
	for i := range tasks {
		tasks[i].ID = i + 1
	}
}
