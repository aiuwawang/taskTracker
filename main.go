package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

const fileName = "tasks.json"

func readTasks() ([]Task, error) {
	// 1. Cek apakah file ada, kalau gak ada buat file baru dengan array kosong
	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		return []Task{}, nil
	}

	// 2. Baca file
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	// 3. Kalau file kosong, return array kosong
	if len(data) == 0 {
		return []Task{}, nil
	}

	// 4. Ubah JSON jadi Slice Task
	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func saveTasks(tasks []Task) error {
	// Ubah Slice Task jadi JSON (pake Indent biar rapi dibaca manusia)
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	// Tulis ke file
	return os.WriteFile(fileName, data, 0644)
}

func addTask(desc string) {
	tasks, _ := readTasks()

	newID := 1
	if len(tasks) > 0 {
		newID = tasks[len(tasks)-1].ID + 1
	}

	newTask := Task{
		ID:          newID,
		Description: desc,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	tasks = append(tasks, newTask)
	saveTasks(tasks)
	fmt.Printf("Task added successfully (ID: %d)\n", newID)
}

func listTasks(filter string) {
	tasks, err := readTasks()
	if err != nil {
		fmt.Println("Error reading tasks:", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	fmt.Printf("%-3s | %-20s | %-12s | %-20s\n", "ID", "Description", "Status", "Created At")
	fmt.Println("------------------------------------------------------------------")

	for _, t := range tasks {
		// Logika filter: tampilkan jika filter kosong ATAU status cocok
		if filter == "" || t.Status == filter {
			fmt.Printf("%-3d | %-20s | %-12s | %s\n",
				t.ID, t.Description, t.Status, t.CreatedAt.Format("2006-01-02 15:04"))
		}
	}
}

func updateTask(id int, newDesc string) {
	tasks, _ := readTasks()
	found := false

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Description = newDesc
			tasks[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if found {
		saveTasks(tasks)
		fmt.Println("Task updated successfully")
	} else {
		fmt.Println("Error: Task ID not found")
	}
}

func markStatus(id int, status string) {
	tasks, _ := readTasks()
	found := false

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if found {
		saveTasks(tasks)
		fmt.Printf("Task marked as %s successfully\n", status)
	} else {
		fmt.Println("Error: Task ID not found")
	}
}

func deleteTask(id int) {
	tasks, _ := readTasks()
	indexToDelete := -1

	for i, t := range tasks {
		if t.ID == id {
			indexToDelete = i
			break
		}
	}

	if indexToDelete != -1 {
		// Teknik slicing Go untuk hapus elemen:
		// Mengambil elemen SEBELUM index + elemen SETELAH index
		tasks = append(tasks[:indexToDelete], tasks[indexToDelete+1:]...)
		saveTasks(tasks)
		fmt.Printf("Task ID %d deleted successfully\n", id)
	} else {
		fmt.Println("Error: Task ID not found")
	}
}

func main() {
	args := os.Args

	// Minimal harus ada 2 argumen: [nama_program, command]
	if len(args) < 2 {
		fmt.Println("Usage: task-cli <command> [arguments]")
		return
	}

	command := args[1]

	switch command {
	case "add":
		if len(args) < 3 {
			fmt.Println("Error: Missing task description. Usage: add \"task description\"")
			return
		}
		addTask(args[2])

	case "list":
		filter := ""
		if len(args) > 2 {
			filter = args[2] // Bisa 'done', 'todo', atau 'in-progress'
		}
		listTasks(filter)

	case "update":
		if len(args) < 4 {
			fmt.Println("Error: Missing ID or description. Usage: update <id> \"new description\"")
			return
		}
		id, _ := strconv.Atoi(args[2])
		updateTask(id, args[3])

	case "delete":
		if len(args) < 3 {
			fmt.Println("Error: Missing ID. Usage: delete <id>")
			return
		}
		id, _ := strconv.Atoi(args[2])
		deleteTask(id)

	case "mark-in-progress":
		if len(args) < 3 {
			fmt.Println("Error: Missing ID. Usage: mark-in-progress <id>")
			return
		}
		id, _ := strconv.Atoi(args[2])
		markStatus(id, "in-progress")

	case "mark-done":
		if len(args) < 3 {
			fmt.Println("Error: Missing ID. Usage: mark-done <id>")
			return
		}
		id, _ := strconv.Atoi(args[2])
		markStatus(id, "done")

	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Available commands: add, list, update, delete, mark-in-progress, mark-done")
	}
}
