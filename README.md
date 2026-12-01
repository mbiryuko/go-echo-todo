# go-echo-todo

To-Do REST API на Go + Echo. CRUD над `Task` (хранение в памяти).

## Эндпоинты

| Метод  | Путь        | Действие                    |
|--------|-------------|-----------------------------|
| GET    | /tasks      | список всех задач           |
| POST   | /tasks      | создать задачу              |
| GET    | /tasks/:id  | получить одну задачу        |
| PUT    | /tasks/:id  | изменить / отметить done    |
| DELETE | /tasks/:id  | удалить задачу              |

## Запуск

```bash
go mod tidy
go run main.go
```

## Проверка

```bash
# создать задачу
curl -X POST localhost:3333/tasks -d '{"title":"Сделать задание","done":false}'

# посмотреть все задачи
curl localhost:3333/tasks

# отметить выполненной (id=1)
curl -X PUT localhost:3333/tasks/1 -d '{"title":"Сделать задание","done":true}'

# удалить
curl -X DELETE localhost:3333/tasks/1
```
