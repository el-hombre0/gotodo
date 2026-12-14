# CLI-утилита `gotodo`
## менеджер задач в терминале.

### Описание
- Команды: `add`, `list`, `done`, `rm`, `clear`.
- Хранение в JSON-файле в `~/.gotodo/tasks.json`.
- Цветной вывод (через `fatih/color` или ANSI-коды).
- Свой репозиторий на GitHub с README, MIT-лицензией, минимум 5 осмысленных коммитов.
- Установка через `go install`.
- `golangci-lint` чист.

### Запуск
1. Выполнить ```go install github.com/el-hombre0/gotodo@latest```
2. Перейти в директорию, куда установлен бинарный файл gotodo
3. Создать файл .env:
```
STORAGE_PATH='/home/user/storage.json'
```
STORAGE_PATH - путь к файлу хранилища задач (JSON)
4. Запустить бинарный файл ```./gotodo```