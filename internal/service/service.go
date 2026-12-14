package service

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/el-hombre0/gotodo/internal/types"
)

const FILENAME = "/home/stas/Programming/goprojects/sandbox/gotodo/.gotodo/tasks.json"

func AddTask(taskText string) (int, error) {
	var task types.TaskT
	task.Text = taskText
	task.IsDone = false
	id, err := saveNewTask(task)
	if err != nil {
		return 0, fmt.Errorf("ошибка во время сохранения данных в файл: %v", err)
	}
	return id, nil
}

func ListTasks() ([]types.TaskT, error) {
	tasks, err := getAllTasks()
	if err != nil {
		return nil, fmt.Errorf("ошибка во время получения списка всех задач: %v", err)
	}
	return tasks, nil

}

func DoneTask(id int) (types.TaskT, error) {
	tasks, err := getAllTasks()
	if err != nil {
		return types.TaskT{}, fmt.Errorf("ошибка во время получения списка всех задач: %v", err)
	}
	var targetTask types.TaskT
	for i := range tasks {
		if tasks[i].Id == id {
			tasks[i].IsDone = true
			targetTask = tasks[i]
		}
	}
	if targetTask.Text == "" {
		return types.TaskT{}, fmt.Errorf("не найдена задача с указанным ID")
	}

	err = saveTasksList(tasks, FILENAME)
	if err != nil {
		return types.TaskT{}, fmt.Errorf("не удалось сохранить весь список задач в файл: %v", err)
	}

	return targetTask, nil
}

/*
Функция RemoveTask выполняет удаление задачи по переданному id из хранилища
*/
func RemoveTask(id int) (types.TaskT, error) {
	tasks, err := getAllTasks()
	if err != nil {
		return types.TaskT{}, fmt.Errorf("ошибка во время получения списка всех задач: %v", err)
	}

	idPresented := slices.ContainsFunc(tasks, func(t types.TaskT) bool {
		return t.Id == id
	})

	var taskToBeDeleted types.TaskT

	if idPresented {
		taskToBeDeleted = tasks[id]
		tasks = slices.Delete(tasks, id, id+1)
	} else {
		return types.TaskT{}, fmt.Errorf("задача с переданным ID не найдена в списке")
	}

	err = saveTasksList(tasks, FILENAME)

	if err != nil {
		return types.TaskT{}, fmt.Errorf("не удалось удалить задачу по переданному ID: %v", err)
	}

	return taskToBeDeleted, nil
}

func ClearAllTasks() error {
	err := os.Remove(FILENAME)
	if err != nil {
		return fmt.Errorf("не удалось удалить указанный файл")
	}
	return nil
}

func saveTasksList(tasks []types.TaskT, filePath string) error {
	data, err := json.MarshalIndent(tasks, "", "    ")
	if err != nil {
		return fmt.Errorf("ошибка во время сериализациии данных в JSON: %v", err)
	}
	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return fmt.Errorf("ошибка во время сохранения данных в файл: %v", err)
	}
	return nil
}

// func checkTaskAvailability(id int) (bool, error){
// 	tasks, err := getAllTasks()
// 	for _, t := range(tasks){
// 		if t.Id == id
// 	}
// }

func saveNewTask(task types.TaskT) (int, error) {
	filePath := FILENAME

	tasks, err := getAllTasks()
	if err != nil {
		return 0, fmt.Errorf("не удалось извлечь все задачи из файла: %v", err)
	}

	maxTaskId, err := findMaxTaskId(tasks)

	task.Id = maxTaskId + 1

	tasks = append(tasks, task)

	err = saveTasksList(tasks, filePath)
	if err != nil {
		return 0, fmt.Errorf("не удалось сохранить весь список задач в файл: %v", err)
	}
	return task.Id, nil
}

func getAllTasks() ([]types.TaskT, error) {
	tasks := make([]types.TaskT, 32)
	rawData, err := os.ReadFile(FILENAME)
	if err != nil {
		return nil, fmt.Errorf("ошибка во время чтения файла хранилища: %v", err)
	}

	if len(bytes.TrimSpace(rawData)) == 0 {
		return []types.TaskT{}, nil
	}

	err = json.Unmarshal(rawData, &tasks)
	if err != nil {
		return nil, fmt.Errorf("не удалось десериализовать JSON данные в структуру: %v", err)
	}
	return tasks, nil
}

func findMaxTaskId(tasks []types.TaskT) (int, error) {
	if len(tasks) == 0 {
		return 0, nil
	}
	maxId := slices.MaxFunc(tasks, func(a, b types.TaskT) int {
		return cmp.Compare(a.Id, b.Id)
	})
	return maxId.Id, nil
}
