// task manager CLI tool
// allows you to add, list, check off [done], delete tasks, update tasks
// tasks saved in
// tasks.json file

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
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

	for {
		showTasks()
		command := getUserInput("\nEnter your choice: ")

		switch command {
		case "1":
			fmt.Println("")
			listTasks()
		case "2":
			fmt.Println("")
			description := getUserInput("Enter Task Descriptio:")
			addTask(description)
			saveTasks()
		case "3":
			fmt.Println("")
			listTasks()
			idStr := getUserInput("Which Task is completed?") // This is the id of task we want to mark done
			id, _ := strconv.Atoi(idStr)
			markDone(id)
		case "4":
			fmt.Println("")
			listTasks()
			idStr := getUserInput("Enter Task to Delete")
			id, _ := strconv.Atoi(idStr)
			deleteTask(id)
		case "5":
			fmt.Println("")
			listTasks()
			idStr := getUserInput("Which task do you want to update?")
			id, _ := strconv.Atoi(idStr)
			update := getUserInput("Update to: ")
			updateTask(id, update)
		case "6":
			fmt.Println("\nExiting the To-Do application.")
			return
		default:
			fmt.Println("\nUnknown command. Please try again: ", command)
		}
	}
}

// Printing out list of Options
func showTasks() {
	fmt.Println("\nMenu")
	fmt.Println("1. Show Tasks")
	fmt.Println("2. Add Task")
	fmt.Println("3. Mark Task as Completed")
	fmt.Println("4. Delete Task")
	fmt.Println("5. Update Task")
	fmt.Println("6. Exit")
}

// funtion that gets the input from the user
func getUserInput(prompt string) string {
	reader := bufio.NewReader(os.Stdin) // reader that reads from std input - keyboard
	fmt.Println(prompt)
	input, _ := reader.ReadString('\n') // reads user input until enter key is pressed
	return strings.TrimSpace(input)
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
	fmt.Println("ID | Status| Task")
	for _, t := range tasks {
		status := " "
		if t.Done {
			status = "X"
		}
		fmt.Printf("%-5d [%-2s]   %s  \n", t.ID, status, t.Description)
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
		fmt.Println("\nError loading tasks: ", err)
	}
}

func updateTask(id int, update string) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Description = update
			saveTasks()
			fmt.Printf("\nTask %s updated\n", tasks[i].Description)
			return
		}
	}
	fmt.Println("\nTask not found")
}

func markDone(id int) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			saveTasks()
			fmt.Printf("\nTask \"%s\" marked as done.\n", tasks[i].Description)
			return
		}
	}
	fmt.Println("\nTask not found")
}

func deleteTask(id int) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			reorderTasks()
			saveTasks()
			fmt.Printf("\nTask %d deleted.\n", id)
			return
		}
	}
	fmt.Println("\nTask not found")
}

func reorderTasks() {
	for i := range tasks {
		tasks[i].ID = i + 1
	}
}
