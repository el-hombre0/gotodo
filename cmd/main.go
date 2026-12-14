package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"

	"github.com/el-hombre0/gotodo/internal/service"

)


func main(){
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
			if scnr.Scan(){
				taskText = scnr.Text()
			}
			if err = scnr.Err(); err != nil {
				slog.Error(fmt.Sprintf("ошибка во время считывания задачи: %v", err))
			}
			taskId, err := service.AddTask(taskText)
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось добавить задачу в список задач: %v", err))
				continue
			}
			fmt.Printf("ID добавленной задачи: %d\n", taskId)

		case "list":
			tasks, err := service.ListTasks()
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось побработать запрос на получения списка всех задач: %v", err))
			}
			for _, t := range tasks {
				fmt.Printf("\n\nID: %d,\ntext: %s,\nisDone: %t\n", t.Id, t.Text, t.IsDone)
			}

		case "done":
			service.DoneTask()

		case "rm":
			service.RemoveTask()

		case "clear":
			service.ClearAllTasks()

		default:
			fmt.Println("команада не распознана, повторите ввод...")
			continue
		}
	}
}