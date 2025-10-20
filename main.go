package main

import (
    "encoding/json"
    "fmt"
    "os"
    "time"
)

type Task struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Status string `json:"status"`
    Date   string `json:"date"`
}

// ➕ افزودن کار جدید
func addTask(title string) {
    file, err := os.ReadFile("tasks.json")
    if err != nil {
        fmt.Println("❌ خطا در خواندن فایل:", err)
        return
    }

    var tasks []Task
    json.Unmarshal(file, &tasks)

    newTask := Task{
        ID:     len(tasks) + 1,
        Title:  title,
        Status: "pending",
        Date:   time.Now().Format("2006-01-02"),
    }

    tasks = append(tasks, newTask)

    updatedData, _ := json.MarshalIndent(tasks, "", "  ")
    os.WriteFile("tasks.json", updatedData, 0644)

    fmt.Println("✅ کار جدید اضافه شد:", title)
}

// 📋 نمایش لیست کارها (با فیلتر وضعیت)
func listTasks() {
    file, err := os.ReadFile("tasks.json")
    if err != nil {
        fmt.Println("❌ خطا در خواندن فایل:", err)
        return
    }

    var tasks []Task
    json.Unmarshal(file, &tasks)

    if len(tasks) == 0 {
        fmt.Println("📭 هنوز هیچ کاری ثبت نشده!")
        return
    }

    // بررسی فیلتر وضعیت
    var filter string
    if len(os.Args) >= 4 && os.Args[2] == "--status" {
        filter = os.Args[3]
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

// 🗑 حذف کار
func deleteTask(id int) {
    file, err := os.ReadFile("tasks.json")
    if err != nil {
        fmt.Println("❌ خطا در خواندن فایل:", err)
        return
    }

    var tasks []Task
    json.Unmarshal(file, &tasks)

    found := false
    var updatedTasks []Task
    for _, t := range tasks {
        if t.ID == id {
            found = true
            continue
        }
        updatedTasks = append(updatedTasks, t)
    }

    if !found {
        fmt.Println("⚠️  کاری با این شناسه پیدا نشد.")
        return
    }

    updatedData, _ := json.MarshalIndent(updatedTasks, "", "  ")
    os.WriteFile("tasks.json", updatedData, 0644)

    fmt.Println("🗑 کار با شناسه", id, "حذف شد.")
}

// ✅ تغییر وضعیت کار به done
func markDone(id int) {
    file, err := os.ReadFile("tasks.json")
    if err != nil {
        fmt.Println("❌ خطا در خواندن فایل:", err)
        return
    }

    var tasks []Task
    json.Unmarshal(file, &tasks)

    found := false
    for i, t := range tasks {
        if t.ID == id {
            tasks[i].Status = "done"
            found = true
            break
        }
    }

    if !found {
        fmt.Println("⚠️  کاری با این شناسه پیدا نشد.")
        return
    }

    updatedData, _ := json.MarshalIndent(tasks, "", "  ")
    os.WriteFile("tasks.json", updatedData, 0644)

    fmt.Println("✅ کار با شناسه", id, "به وضعیت 'done' تغییر کرد.")
}

// 🧠 تابع اصلی
func main() {
    args := os.Args

    if len(args) < 2 {
        fmt.Println("❗ لطفاً یک دستور وارد کنید (add, list, delete, done)")
        return
    }

    command := args[1]

    switch command {
    case "add":
        if len(args) < 3 {
            fmt.Println("❗ لطفاً عنوان کار را وارد کنید.")
            return
        }
        title := args[2]
        addTask(title)

    case "list":
        listTasks()

    case "delete":
        if len(args) < 3 {
            fmt.Println("❗ لطفاً شناسه (ID) کار را وارد کنید.")
            return
        }
        var id int
        fmt.Sscan(args[2], &id)
        deleteTask(id)

    case "done":
        if len(args) < 3 {
            fmt.Println("❗ لطفاً شناسه (ID) کار را وارد کنید.")
            return
        }
        var id int
        fmt.Sscan(args[2], &id)
        markDone(id)

    default:
        fmt.Println("❌ دستور ناشناخته است:", command)
        fmt.Println("دستورات قابل استفاده: add, list, delete, done")
    }
}