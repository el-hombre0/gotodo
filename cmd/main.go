package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"

	"github.com/el-hombre0/gotodo/internal/service"
	// "github.com/joho/godotenv"
)

func main() {
	// if err := godotenv.Load(); err != nil {
	// 	slog.Error("не удалось загрузить файл .env с данными среды окружения")
	// 	return
	// }

	// storagePath := os.Getenv("STORAGE_PATH")
	storagePath := "/home/stas/Programming/goprojects/sandbox/gotodo/.gotodo/tasks.json"

	fmt.Print("####################### Gotodo - менеджер задач в терминале #######################\n")
	var cmd string
	var taskText string
	scnr := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n\n------------Введите команду (add, list, done, rm, clear): \n")
		_, err := fmt.Scan(&cmd)
		if err != nil {
			slog.Error(fmt.Sprintf("ошика во время считывания команды: %v", err))
			continue
		}

		switch cmd {
		case "add":
			fmt.Print("Введите задачу:\n")
			if scnr.Scan() {
				taskText = scnr.Text()
			}
			if err = scnr.Err(); err != nil {
				slog.Error(fmt.Sprintf("ошибка во время считывания задачи: %v", err))
			}
			taskId, err := service.AddTask(taskText, storagePath)
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось добавить задачу в список задач: %v", err))
				continue
			}
			fmt.Printf("ID добавленной задачи: %d\n", taskId)

		case "list":
			tasks, err := service.ListTasks(storagePath)
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось побработать запрос на получения списка всех задач: %v", err))
			}
			if len(tasks) == 0 {
				fmt.Println("Список пуст.")
			} else {
				for _, t := range tasks {
					fmt.Printf("\n\nID: %d,\ntext: %s,\nisDone: %t\n", t.Id, t.Text, t.IsDone)
				}
			}

		case "done":
			var taskId int

			fmt.Println("Введите ID задачи для завершения:")
			_, err := fmt.Scan(&taskId)
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось считать значение ID задачи: %v", err))
				continue
			}
			task, err := service.DoneTask(taskId, storagePath)
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось завершить задачу: %v", err))
				continue
			}
			fmt.Printf("Завершена задача:\n- ID: %d,\n- text: %s,\n- isDone: %t\n", task.Id, task.Text, task.IsDone)

		case "rm":

			var taskId int

			fmt.Println("Введите ID задачи для удаления:")
			_, err := fmt.Scan(&taskId)
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось считать значение ID задачи: %v", err))
				continue
			}
			task, err := service.RemoveTask(taskId, storagePath)
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось удалить задачу: %v", err))
				continue
			}
			fmt.Printf("Удалена задача:\n- ID: %d,\n- text: %s,\n- isDone: %t\n", task.Id, task.Text, task.IsDone)

		case "clear":
			err := service.ClearAllTasks(storagePath)
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось выполнить очистку списка задач: %v", err))
			}
			fmt.Println("Все задачи удалены")

		default:
			fmt.Println("команада не распознана, повторите ввод...")
			continue
		}
	}
}
