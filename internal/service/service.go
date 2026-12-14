package service

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"

	"github.com/el-hombre0/gotodo/internal/types"
)

func AddTask(taskText string, priority int, storagePath string) (int, error) {
	var task types.TaskT
	task.Text = taskText
	task.IsDone = false
	task.Priority = priority
	id, err := saveNewTask(task, storagePath)
	if err != nil {
		return 0, fmt.Errorf("ошибка во время сохранения данных в файл: %v", err)
	}
	return id, nil
}

func ListTasks(storagePath string) ([]types.TaskT, error) {
	tasks, err := getAllTasks(storagePath)
	if err != nil {
		return nil, fmt.Errorf("ошибка во время получения списка всех задач: %v", err)
	}
	return tasks, nil

}

func DoneTask(id int, storagePath string) (types.TaskT, error) {
	tasks, err := getAllTasks(storagePath)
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

	err = saveTasksList(tasks, storagePath)
	if err != nil {
		return types.TaskT{}, fmt.Errorf("не удалось сохранить весь список задач в файл: %v", err)
	}

	return targetTask, nil
}

/*
Функция RemoveTask выполняет удаление задачи по переданному id из хранилища
*/
func RemoveTask(id int, storagePath string) (types.TaskT, error) {
	tasks, err := getAllTasks(storagePath)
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

	err = saveTasksList(tasks, storagePath)

	if err != nil {
		return types.TaskT{}, fmt.Errorf("не удалось удалить задачу по переданному ID: %v", err)
	}

	return taskToBeDeleted, nil
}

func ClearAllTasks(storagePath string) error {
	err := os.Remove(storagePath)
	if err != nil {
		return fmt.Errorf("не удалось удалить указанный файл")
	}
	return nil
}

/*
Функция checkFileExistsAndCreateOtherwise проверяет существование файла filePath и создает его при необходимости.
*/
func checkFileExistsAndCreateOtherwise(filePath string) error {
	_, err := os.Stat(filePath)
	if errors.Is(err, os.ErrNotExist) {
		file, err := os.Create(filePath)
		if err != nil {
			return fmt.Errorf("не удалось создать файл хранилища задач: %v", err)
		}
		defer func() {
			err = file.Close()
			if err != nil {
				slog.Error(fmt.Sprintf("не удалось закрыть файл хранилища задач: %v", err))
			}
		}()
		return nil

	} else if err != nil {
		return fmt.Errorf("не удалось проверить файл: %v", err)
	}
	return nil
}

func saveTasksList(tasks []types.TaskT, filePath string) error {
	data, err := json.MarshalIndent(tasks, "", "    ")
	if err != nil {
		return fmt.Errorf("ошибка во время сериализациии данных в JSON: %v", err)
	}
	err = checkFileExistsAndCreateOtherwise(filePath)
	if err != nil {
		return fmt.Errorf("не удалось проверить существует ли файл: %v", err)
	}

	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return fmt.Errorf("ошибка во время сохранения данных в файл: %v", err)
	}
	return nil
}

func saveNewTask(task types.TaskT, storagePath string) (int, error) {
	tasks, err := getAllTasks(storagePath)
	if err != nil {
		return 0, fmt.Errorf("не удалось извлечь все задачи из файла: %v", err)
	}

	maxTaskId, err := findMaxTaskId(tasks)
	if err != nil {
		return 0, fmt.Errorf("не удалось получить максимальное значение ID из списка задач: %v", err)
	}

	task.Id = maxTaskId + 1

	tasks = append(tasks, task)

	err = saveTasksList(tasks, storagePath)
	if err != nil {
		return 0, fmt.Errorf("не удалось сохранить весь список задач в файл: %v", err)
	}
	return task.Id, nil
}

func getAllTasks(storagePath string) ([]types.TaskT, error) {
	tasks := make([]types.TaskT, 32)
	err := checkFileExistsAndCreateOtherwise(storagePath)
	if err != nil {
		return nil, fmt.Errorf("не удалось проверить существование файла %s: %v", storagePath, err)
	}

	rawData, err := os.ReadFile(storagePath)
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

/*
Функция findMaxTaskId возвращает максимальное значение ID в списке задач
*/
func findMaxTaskId(tasks []types.TaskT) (int, error) {
	if len(tasks) == 0 {
		return -1, nil
	}
	maxId := slices.MaxFunc(tasks, func(a, b types.TaskT) int {
		return cmp.Compare(a.Id, b.Id)
	})
	return maxId.Id, nil
}
