# Casino Edu

Учебный симулятор на Go по заданию [гошка.pdf](гошка.pdf). Структура сервисов следует [DALLAC/url-shortener](https://github.com/DALLAC/url-shortener). Все расчёты идут в виртуальных фишках.

## Запуск

Нужны Go 1.27.1+, Docker Compose v2, Make и OpenSSL с поддержкой `-addext`. Команды выполняются из корня проекта.

```sh
make up
```

Откройте [https://localhost:8443](https://localhost:8443), примите локальный самоподписанный сертификат и нажмите «Войти». Логин **player**, пароль **player**. Используйте именно localhost, этот адрес зарегистрирован в Keycloak.

Стартовый баланс 1000 фишек. Выберите орла или решку и ставку от 1 до 100. При совпадении банк начисляет двойную ставку, иначе ставка остаётся списанной.

```sh
make test                 # тесты правил и переходов раунда
make coverage             # покрытие всех пакетов, отчёт build/coverage.html и проверка порога 50%
go vet ./...
python3 scripts/smoke.py  # вход tester через PKCE и ставка в одну фишку
docker compose logs -f game bank
make down                 # остановка с сохранением данных PostgreSQL
```

После изменения Go-кода повторите `make up`. Make собирает Linux-бинарники под архитектуру хоста, генерирует сертификат в build и запускает Compose. Сгенерированный Go-код gRPC включён в проект. Для изменения контракта установите protoc, protoc-gen-go и protoc-gen-go-grpc и выполните `make generate`.

## Проверка через Swagger UI

1. Откройте [Swagger UI](https://localhost:8443/swagger/) через ссылку **API** на главной странице.
2. Нажмите **Authorize**, оставьте `casino-web` и `openid`, поле client secret оставьте пустым. Нажмите **Authorize** в окне и войдите через Keycloak. Для тестов используйте логин `tester` и пароль `player`.
3. Закройте диалог кнопкой **Close**. Раскройте GET /players/me/balance и нажмите **Try it out → Execute**.
4. Выполните POST /rounds с примером на одну фишку. Скопируйте roundId из ответа 202 в GET /rounds/{roundId}. При истечении токена выберите **Authorize → Logout** и авторизуйтесь снова.

[Спецификация OpenAPI](frontend/swagger/openapi.yaml) и Swagger UI 5.36.0 обслуживаются игровым сервисом на том же HTTPS-порту. Внутренние методы банка доступны только через gRPC. При обновлении ранее запущенного стенда пересоздайте dev-контейнер Keycloak командой `docker compose up -d --force-recreate --no-deps --wait keycloak`, чтобы импортировать новый redirect URI. Это завершит активные сеансы.

## API

Клиент проходит Authorization Code + PKCE S256 в realm Casino через casino-web. Все REST-запросы требуют `Authorization: Bearer <access_token>` с аудиторией game-api и ролью USER или ADMIN. Владельцем служит sub токена. Обе роли видят только собственные данные.

| Метод | Путь | Результат |
|---|---|---|
| POST | /api/v1/rounds | 202, новый раунд и roundId |
| GET | /api/v1/rounds/{roundId} | Статус, исход и выплата |
| GET | /api/v1/players/me/rounds?page=1 | История по 20 записей |
| GET | /api/v1/players/me/balance | Баланс через gRPC |
| GET | /api/v1/games/coin/rules | Правила и лимиты |

Тело POST

```json
{"gameId":"coin","choice":"heads","bet":10}
```

Допустимы heads и tails. Каждый POST создаёт новый раунд. Для ожидания результата опрашивайте GET по roundId. Промежуточные состояния DEBIT, CREDIT и REFUND соответствуют ожидаемой операции. Конечные состояния — FINISHED, REJECTED и REFUNDED. Поле payout содержит полную выплату за победу.

## Устройство

- В cmd находятся точки входа game-service и bank-service. В internal/bootstrap собираются зависимости. Обработчики запросов лежат в internal/api, правила расчёта в internal/services, запросы к данным в internal/storage.
- Игра сохраняет раунд в PostgreSQL. Фоновая задача выбирает ожидающие раунды и отправляет команды в bank.operations.commands.v1. При отсутствии результата через 10 секунд повторяет тот же operationId.
- Банк блокирует строку счёта, проверяет operationId, меняет баланс и записывает операцию в одной транзакции. Затем отправляет результат в bank.operations.results.v1. Повтор команды возвращает сохранённый результат. Игра сверяет операцию и меняет только ожидаемое состояние. При ошибке розыгрыша или отказе в выплате запрашивает REFUND.
- [BankService](api/bank_api/bank.proto) доступен внутри Compose на bank:9000. Для GetBalance, GetOperation и ListTransactions нужны соответственно balance.read, operations.read и transactions.read. Игра получает служебный токен Client Credentials с аудиторией bank-api. Оба сервиса проверяют JWT по кешируемым ключам JWKS. Срок токена 180 секунд.
- Redis кеширует правила на минуту, завершённые раунды на час и первую страницу истории на три секунды. Изменения раунда сбрасывают кеш истории.
- В Kafka действуют ACL для game и bank. Административный listener доступен только на loopback контейнера брокера. Пользовательские JWT через Kafka не передаются.

Стенд рассчитан на локальную разработку. Учётные данные демонстрационные, Keycloak работает в dev-режиме, внутренние соединения без TLS. Сервисы используют отдельные таблицы общей БД. Наружу опубликован только HTTPS-порт на 127.0.0.1.
