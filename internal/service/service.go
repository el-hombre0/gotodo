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

func AddTask(taskText string) (int, error){
	var task types.TaskT
	task.Text = taskText
	task.IsDone = false
	id, err := saveToFile(task)
	if err != nil {
		return 0, fmt.Errorf("ошибка во время сохранения данных в файл: %v", err)
	}
	return id, nil
}

func ListTasks() ([]types.TaskT, error){
	tasks, err := getAllTasks()
	if err != nil {
		return nil, fmt.Errorf("ошибка во время получения списка всех задач: %v", err)
	}
	return tasks, nil

}

func DoneTask() {

}

func RemoveTask() {

}

func ClearAllTasks() {

}

func saveToFile(task types.TaskT) (int, error) {
	filePath := FILENAME

	tasks, err := getAllTasks()
	if err != nil {
		return 0, fmt.Errorf("не удалось извлечь все задачи из файла: %v", err)
	}

	maxTaskId, err := findMaxTaskId(tasks)

	task.Id = maxTaskId + 1

	tasks = append(tasks, task)

	data, err := json.MarshalIndent(tasks, "", "    ")
	if err != nil {
		return 0, fmt.Errorf("ошибка во время сериализациии данных в JSON: %v", err)
	}
	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return 0, fmt.Errorf("ошибка во время сохранения данных в файл: %v", err)
	}
	return task.Id, nil
}

func getAllTasks() ([]types.TaskT, error){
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