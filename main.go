package main

import (
    "fmt"
    "bufio"
    "os"
    "strings"
)

// Vazifa strukturasi
type Task struct {
    ID      int
    Title   string
    Done    bool
}

// Vazifalar ro'yxati
var tasks []Task
var nextID = 1

func addTask(title string) {
    task := Task{ID: nextID, Title: title, Done: false}
    tasks = append(tasks, task)
    nextID++
    fmt.Println("Vazifa qo'shildi:", title)
}

func listTasks() {
    if len(tasks) == 0 {
        fmt.Println("Vazifalar ro'yxati bo'sh!")
        return
    }
    fmt.Println("\nVazifalar ro'yxati:")
    for _, task := range tasks {
        status := " "
        if task.Done {
            status = "✓"
        }
        fmt.Printf("[%s] %d: %s\n", status, task.ID, task.Title)
    }
}

func deleteTask(id int) {
    for i, task := range tasks {
        if task.ID == id {
            tasks = append(tasks[:i], tasks[i+1:]...)
            fmt.Println("Vazifa o'chirildi:", id)
            return
        }
    }
    fmt.Println("Vazifa topilmadi:", id)
}

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    for {
        fmt.Println("\nTo-do List Ilovasi")
        fmt.Println("1. Vazifa qo'shish")
        fmt.Println("2. Vazifalarni ko'rish")
        fmt.Println("3. Vazifa o'chirish")
        fmt.Println("4. Chiqish")
        fmt.Print("Tanlovni kiriting (1-4): ")

        scanner.Scan()
        choice := strings.TrimSpace(scanner.Text())

        switch choice {
        case "1":
            fmt.Print("Vazifa nomini kiriting: ")
            scanner.Scan()
            title := strings.TrimSpace(scanner.Text())
            if title != "" {
                addTask(title)
            } else {
                fmt.Println("Vazifa nomi bo'sh bo'lmasligi kerak!")
            }
        case "2":
            listTasks()
        case "3":
            fmt.Print("O'chirmoqchi bo'lgan vazifa ID'sini kiriting: ")
            scanner.Scan()
            idStr := strings.TrimSpace(scanner.Text())
            var id int
            _, err := fmt.Sscanf(idStr, "%d", &id)
            if err != nil {
                fmt.Println("Noto'g'ri ID kiritildi!")
                continue
            }
            deleteTask(id)
        case "4":
            fmt.Println("Ilovadan chiqildi!")
            return
        default:
            fmt.Println("Noto'g'ri tanlov, iltimos 1-4 orasida tanlang!")
        }
    }
}