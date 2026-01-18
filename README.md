# TODO Scheduler (дипломный проект на Go)

Веб-сервер планировщика задач.
Сервер хранит в БД SQLite и поддерживает повторяющиеся задачи.
Реализованы функции добавления, редактирования, удаления и отметки об выполнении задач.

# Реализованные задачи со звездочкой *

Выполнены:
- Настройка порта через переменную окружения 'TODO_PORT'
- Настройка пути к БД через переменную окружения 'TODO_DBFILE'
- Полная поддержка правил повторения задач
- Поиск задач через окно поиска 

Не выполнено:
- Сборка/запуск через Docker

# Запуск локально из корня проекта(bash)

go run .

# Cервер: http://localhost:7540/
# БД: ./scheduler.db (создаётся автоматически при отсутствии файла)

# Параметры для 'tests/settings.go'
var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = true
var Search = true
var Token = ``

# Инструкция по запуску тестов

1. Установите параметры для тестов в 'tests/settings.go'.
2. Запустите сервер в отдельном терминале из корня проекта:
   go run .
3. Запустите тесты в отдельном терминале из корня проекта:
   go test ./tests

   Либо по отдельности:
   go test -run ^TestApp$ ./tests
   go test -run ^TestDB$ ./tests
   go test -run ^TestNextDate$ ./tests
   go test -run ^TestAddTask$ ./tests
   go test -run ^TestTasks$ ./tests
   go test -run ^TestTask$ ./tests
   go test -run ^TestEditTask$ ./tests
   go test -run ^TestDone$ ./tests
   go test -run ^TestDelTask$ ./tests