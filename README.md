# ПЗ №12 — OpenAPI и Swagger UI

Бекетов Александр Павлович, ЭФМО-01-26. Дата: 23.12.2026.

Проект продолжает Notes API из практики 11 в отдельной папке. Code-first: комментарии над пятью обработчиками → swag → docs/swagger.json, swagger.yaml, docs.go. Из Swagger 2 формируется OpenAPI 3 с проверкой kin-openapi и экспортом api/openapi.yaml; исходный YAML экспортируется в api/swagger.yaml. Требуется Go 1.25+. Проверено с Go 1.27.5, swag 1.16.6, http-swagger 1.3.4, kin-openapi 0.152.0, ReDoc 3.0.1.

## Генерация и запуск

```powershell
.\scripts\generate.ps1
$env:API_TOKEN='local-notes-token'
go run ./cmd/api
```

Открыть http://localhost:8080/docs (Swagger UI) или http://localhost:8080/redoc. Параметры API_TOKEN задаются в текущем окне; .env.example служит образцом. /openapi.yaml возвращает спецификацию OpenAPI 3. ReDoc встроен локальным файлом и подключён как JavaScript-модуль. Для изменения API обновите аннотации и повторите generate.ps1.

Эквивалентные команды генерации:

```powershell
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/api/main.go -o docs
go run ./cmd/doccheck
```

## Авторизация и проверка

В Swagger UI нажмите Authorize и введите `Bearer ` и значение API_TOKEN. Схема BearerAuth описывает заголовок Authorization; сервер проверяет значение из переменной окружения. Это Bearer-доступ к API без выдачи JWT. Сами страницы документации доступны без токена.

```powershell
$env:API_TOKEN='local-notes-token' # В окне клиента то же значение
Invoke-RestMethod 'http://localhost:8080/api/v1/notes?limit=5&page=1&q=first' -Headers @{Authorization='Bearer '+$env:API_TOKEN}
go test -v ./...
go vet ./...
go build -o bin/app.exe ./cmd/api
```

Описаны пять операций, модели Note/NoteCreate/NoteUpdate с примерами, статусы и ошибки. GET списка поддерживает page, limit (1–100), q и X-Total-Count. Без правильного Bearer — 401. Если изменены аннотации, но UI показывает старое описание, перегенерируйте docs и перезапустите Go. Сообщение swag об отсутствии Go-файлов в корне не мешает генерации: main находится в cmd/api.
