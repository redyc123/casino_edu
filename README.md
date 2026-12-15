# Casino Edu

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

## PostgreSQL и Redis

`make storage-up` запускает оба хранилища без приложения. Для каждого префикса
`storage-`, `postgres-` и `redis-` доступны команды `up`, `status`, `check`,
`logs`, `restart`, `stop` и `down`. Здесь `down` и `stop` останавливают
выбранные контейнеры с сохранением данных. Например, `make redis-logs`
показывает последние 100 строк и продолжает вывод до Ctrl+C.

```sh
make storage-check
make postgres-init         # создать недостающие таблицы и индексы без запуска bank и game
make postgres-cli          # интерактивный psql
make postgres-tables
make postgres-accounts     # до 50 счетов
make postgres-operations   # последние 50 операций
make postgres-rounds       # последние 50 раундов
make postgres-query SQL='SELECT status, count(*) FROM rounds GROUP BY status'
make postgres-dump         # перезаписывает build/postgres.dump, путь задаётся через DUMP

make redis-cli
make redis-info
make redis-size
make redis-keys PATTERN='round:*'   # без PATTERN покажет все ключи
make redis-get KEY=rules:coin
make redis-ttl KEY=rules:coin
make redis-set KEY=demo VALUE=test TTL=30  # по умолчанию 60 секунд
make redis-del KEY=demo
```

Перед сбросом или восстановлением PostgreSQL остановите приложение
(`make down`, затем `make storage-up`). После изменения БД очистите кеш
Redis. Журнал Kafka при этом сохраняется.

```sh
make postgres-reset CONFIRM=yes    # очистить accounts, operations и rounds
make postgres-restore CONFIRM=yes  # заменить объекты из дампа, путь задаётся через DUMP
make redis-flush CONFIRM=yes       # удалить все ключи текущей БД Redis
```

## Регистрация

На [главной странице](https://localhost:8443/) нажмите **Регистрация**. Заполните форму Keycloak и подтвердите создание аккаунта. После регистрации браузер вернётся в игру. Новый игрок получает роль USER, 1000 учебных фишек и пустую историю. Для повторного входа используйте **Войти**. В Swagger UI регистрация также доступна через форму входа Keycloak.

Пароль обрабатывает Keycloak. Для локального стенда подтверждение почты отключено. Аккаунты сохраняются в отдельном томе `keycloak_data` после `make down`. При первом обновлении со старой версии повторите `make up` и войдите заново.

## Проверка через Swagger UI

1. Откройте [Swagger UI](https://localhost:8443/swagger/) через ссылку **API** на главной странице.
2. Нажмите **Authorize**, оставьте `casino-web` и `openid`, поле client secret оставьте пустым. Нажмите **Authorize** в окне и войдите через Keycloak. Для тестов используйте логин `tester` и пароль `player`.
3. Закройте диалог кнопкой **Close**. Раскройте GET /players/me/balance и нажмите **Try it out → Execute**.
4. Выполните POST /rounds с примером на одну фишку. Скопируйте roundId из ответа 202 в GET /rounds/{roundId}. При истечении токена выберите **Authorize → Logout** и авторизуйтесь снова.

[Спецификация OpenAPI](frontend/swagger/openapi.yaml) и Swagger UI 5.36.0 обслуживаются игровым сервисом на том же HTTPS-порту. Внутренние методы банка доступны только через gRPC. Keycloak импортирует config/realm.json при первом создании realm. Изменения этого файла не перезаписывают существующий realm в томе keycloak_data.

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

## Kafka UI

Откройте [список топиков](http://127.0.0.1:8080/ui/clusters/casino/all-topics) в кластере **casino**. Интерфейс работает в режиме чтения. Отдельный вход не требуется, порт доступен только на локальном компьютере.

1. Сделайте ставку в игре или Swagger UI и запомните `roundId`.
2. В [commands → Messages](http://127.0.0.1:8080/ui/clusters/casino/all-topics/bank.operations.commands.v1/messages) раскройте последнее сообщение. Игра отправляет банку команду `DEBIT` на списание ставки.
3. В [results → Messages](http://127.0.0.1:8080/ui/clusters/casino/all-topics/bank.operations.results.v1/messages) найдите запись с тем же `operationId`. Банк отвечает `OK` или `REJECTED`. При выигрыше для того же `roundId` появится ещё одна пара сообщений с типом `CREDIT`.
4. В **Consumers** видны группы `bank` и `game`. Показатель Lag показывает, на сколько сообщений группа отстаёт от конца журнала.

Для запуска только брокера, настройки прав и интерфейса используйте `docker compose up -d kafka-ui`. Журнал хранится в томе `kafka_data` и сохраняется после `make down` в пределах срока хранения Kafka. Для просмотра выделен пользователь `viewer` без прав записи.

## Устройство

- В cmd находятся точки входа game-service и bank-service. В internal/bootstrap собираются зависимости. Обработчики запросов лежат в internal/api, правила расчёта в internal/services, запросы к данным в internal/storage.
- Игра сохраняет раунд в PostgreSQL. Фоновая задача выбирает ожидающие раунды и отправляет команды в bank.operations.commands.v1. При отсутствии результата через 10 секунд повторяет тот же operationId.
- Банк блокирует строку счёта, проверяет operationId, меняет баланс и записывает операцию в одной транзакции. Затем отправляет результат в bank.operations.results.v1. Повтор команды возвращает сохранённый результат. Игра сверяет операцию и меняет только ожидаемое состояние. При ошибке розыгрыша или отказе в выплате запрашивает REFUND.
- [BankService](api/bank_api/bank.proto) доступен внутри Compose на bank:9000. Для GetBalance, GetOperation и ListTransactions нужны соответственно balance.read, operations.read и transactions.read. Игра получает служебный токен Client Credentials с аудиторией bank-api. Оба сервиса проверяют JWT по кешируемым ключам JWKS. Срок токена 180 секунд.
- Redis кеширует правила на минуту, завершённые раунды на час и первую страницу истории на три секунды. Изменения раунда сбрасывают кеш истории.
- В Kafka действуют ACL для game и bank. Административный listener доступен только на loopback контейнера брокера. Пользовательские JWT через Kafka не передаются.

Стенд рассчитан на локальную разработку. Учётные данные демонстрационные, Keycloak работает в dev-режиме, внутренние соединения без TLS. Сервисы используют отдельные таблицы общей БД. На 127.0.0.1 опубликованы HTTPS-порт игры 8443 и HTTP-порт Kafka UI 8080.
