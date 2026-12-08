package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Date   string `json:"date"`
}

// Reserve all existing IDs before assigning new ones to legacy duplicates.
func newIDAllocator(tasks []Task) func() int {
	used := make(map[int]bool, len(tasks))
	highest := 0
	for _, task := range tasks {
		used[task.ID] = true
		if task.ID > highest {
			highest = task.ID
		}
	}
	return func() int {
		for {
			highest++
			if highest <= 0 {
				highest = 1
			}
			if !used[highest] {
				used[highest] = true
				return highest
			}
		}
	}
}

func normalizeIDs(tasks []Task) {
	seen := make(map[int]bool)
	var allocate func() int
	for i, task := range tasks {
		if seen[task.ID] {
			if allocate == nil {
				allocate = newIDAllocator(tasks)
			}
			tasks[i].ID = allocate()
		}
		seen[tasks[i].ID] = true
	}
}

const taskFile = "tasks.json"
const lockDir = ".tasks.json.lock"

func loadTasks() ([]Task, error) {
	file, err := os.ReadFile(taskFile)
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("خطا در خواندن فایل: %w", err)
	}
	var tasks []Task
	if err := json.Unmarshal(file, &tasks); err != nil {
		return nil, fmt.Errorf("فایل %s معتبر نیست: %w", taskFile, err)
	}
	// Older versions wrote null after deleting the last task.
	if tasks == nil {
		tasks = []Task{}
	}
	normalizeIDs(tasks)
	return tasks, nil
}

func saveTasks(tasks []Task) error {
	// Check write access before replacing an existing file, and preserve its permissions.
	mode := os.FileMode(0600)
	current, err := os.OpenFile(taskFile, os.O_WRONLY, 0)
	if err == nil {
		info, statErr := current.Stat()
		closeErr := current.Close()
		if statErr != nil {
			return statErr
		}
		if closeErr != nil {
			return closeErr
		}
		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(".", ".tasks-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	encoder := json.NewEncoder(tmp)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tasks); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), taskFile)
}

func listTasks(tasks []Task, filter string) {
	if len(tasks) == 0 {
		fmt.Println("📭 هنوز هیچ کاری ثبت نشده!")
		return
	}
	fmt.Println("📝 لیست کارها:")
	for _, t := range tasks {
		if filter != "" && t.Status != filter {
			continue
		}
		statusEmoji := "🕓"
		if t.Status == "done" {
			statusEmoji = "✅"
		}
		fmt.Printf("%d. %s (%s) [%s]\n", t.ID, t.Title, t.Date, statusEmoji)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("لطفاً یک دستور وارد کنید (add, list, delete, done)")
	}
	command := args[0]
	var id int
	switch command {
	case "list":
		tasks, err := loadTasks()
		if err != nil {
			return err
		}
		var filter string
		if len(args) >= 3 && args[1] == "--status" {
			filter = args[2]
		}
		listTasks(tasks, filter)
		return nil
	case "add":
		if len(args) < 2 {
			return errors.New("لطفاً عنوان کار را وارد کنید")
		}
	case "done", "delete":
		if len(args) < 2 {
			return errors.New("لطفاً شناسه (ID) کار را وارد کنید")
		}
		var err error
		id, err = strconv.Atoi(args[1])
		if err != nil || id < 1 {
			return errors.New("شناسه باید یک عدد صحیح مثبت باشد")
		}
	default:
		return fmt.Errorf("دستور ناشناخته: %s (add, list, delete, done)", command)
	}

	// Serialize read-modify-write operations across CLI processes.
	if err := os.Mkdir(lockDir, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("فایل کارها قفل است (%s)؛ دوباره تلاش کنید", lockDir)
		}
		return err
	}
	defer os.Remove(lockDir)
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	var message string
	if command == "add" {
		allocate := newIDAllocator(tasks)
		tasks = append(tasks, Task{
			ID: allocate(), Title: args[1], Status: "pending",
			Date: time.Now().Format("2006-01-02"),
		})
		message = "✅ کار جدید اضافه شد: " + args[1]
	} else {
		index := -1
		for i, t := range tasks {
			if t.ID == id {
				index = i
				break
			}
		}
		if index == -1 {
			return errors.New("کاری با این شناسه پیدا نشد")
		}
		if command == "delete" {
			tasks = append(tasks[:index], tasks[index+1:]...)
			message = fmt.Sprintf("🗑 کار با شناسه %d حذف شد.", id)
		} else {
			tasks[index].Status = "done"
			message = fmt.Sprintf("✅ کار با شناسه %d به وضعیت 'done' تغییر کرد.", id)
		}
	}
	if err := saveTasks(tasks); err != nil {
		return fmt.Errorf("خطا در ذخیرهٔ فایل: %w", err)
	}
	fmt.Println(message)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "❌", err)
		os.Exit(1)
	}
}
