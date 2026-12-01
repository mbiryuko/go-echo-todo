# go-echo-todo

Go + Echo негізінде жасалған To-Do REST API. `Task` үшін CRUD (деректер жадыда сақталады).

## Эндпоинттер

| Әдіс   | Жол         | Әрекеті                      |
|--------|-------------|------------------------------|
| GET    | /tasks      | барлық тапсырмалар тізімі    |
| POST   | /tasks      | тапсырма құру                |
| GET    | /tasks/:id  | бір тапсырманы алу           |
| PUT    | /tasks/:id  | өзгерту / орындалды деп белгілеу |
| DELETE | /tasks/:id  | тапсырманы жою                |

## Іске қосу

\`\`\`bash
go mod tidy
go run main.go
\`\`\`

## Тексеру

\`\`\`bash
# тапсырма құру
curl -X POST localhost:3333/tasks -H "Content-Type: application/json" -d '{"title":"Тапсырманы орындау","done":false}'

# барлық тапсырмаларды қарау
curl localhost:3333/tasks

# орындалды деп белгілеу (id=1)
curl -X PUT localhost:3333/tasks/1 -H "Content-Type: application/json" -d '{"title":"Тапсырманы орындау","done":true}'

# жою
curl -X DELETE localhost:3333/tasks/1
\`\`\`
