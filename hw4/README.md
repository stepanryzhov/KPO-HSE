# ВышМаркет

Сервис заказов и асинхронных оплат на Go, PostgreSQL и Kafka. Клиент работает с Gateway по HTTP. Суммы передаются целыми числами в копейках.

## Запуск

Из корня проекта:

```bash
docker compose up --build -d
```

Gateway доступен по адресу [http://localhost:8080](http://localhost:8080). Compose запускает пять контейнеров. Orders и Payments ждут подключения к своим базам и применяют миграции перед запуском. Если во время старта Gateway отвечает `502`, повторите запрос, когда оба сервиса запустятся. При необходимости посмотреть их вывод:

```bash
docker compose logs -f orders payments
```

Остановка — `docker compose down`. Именованные тома сохраняют данные PostgreSQL и Kafka.

## API и пробный заказ

Все шесть операций описаны в [OpenAPI](api/openapi.yaml). Файл можно открыть в Swagger Editor или импортировать в Postman. Для всех запросов вручную задайте один и тот же `X-User-Id`.

| Метод и путь | Действие | Успех |
| --- | --- | --- |
| `POST /api/accounts` | Создать счёт с нулевым балансом | `201` |
| `POST /api/accounts/top-ups` | Пополнить счёт на `amount_minor` | `200` |
| `GET /api/accounts/balance` | Посмотреть баланс | `200` |
| `POST /api/orders` | Создать заказ с суммой `amount_minor` и поставить оплату в очередь | `201`, статус `NEW` |
| `GET /api/orders` | Получить свои заказы | `200` |
| `GET /api/orders/{id}` | Получить свой заказ и текущий статус | `200` |

Пример использует `curl` и `jq`. Новый идентификатор пользователя позволяет повторить сценарий на сохранённой базе.

```bash
base=http://localhost:8080
user_header="X-User-Id: demo-$(date +%s)"

curl -fsS -X POST -H "$user_header" "$base/api/accounts"
curl -fsS -X POST -H "$user_header" -H 'Content-Type: application/json' \
  -d '{"amount_minor":10000}' "$base/api/accounts/top-ups"

order_id=$(curl -fsS -X POST -H "$user_header" -H 'Content-Type: application/json' \
  -d '{"amount_minor":8000,"description":"Подарок"}' "$base/api/orders" | jq -r '.id')

for attempt in $(seq 1 30); do
  order=$(curl -fsS -H "$user_header" "$base/api/orders/$order_id") || break
  printf '%s\n' "$order" | jq -e '.status != "NEW"' >/dev/null && break
  sleep 1
done
printf '%s\n' "$order"

curl -fsS -H "$user_header" "$base/api/orders"
curl -fsS -H "$user_header" "$base/api/accounts/balance"
```

После успешной оплаты заказ имеет статус `FINISHED`, остаток составляет `2000`. Повторите покупку на `8000` с тем же пользователем, чтобы проверить отказ. Новый заказ перейдёт в `CANCELLED`, баланс останется `2000`. Такой же статус получит заказ пользователя без счёта.

## Как проходит оплата

Gateway передаёт HTTP-запросы в Orders или Payments. У каждого сервиса своя база в одном PostgreSQL. Orders хранит заказы, Payments — счета и результаты оплат. Между собой сервисы обмениваются сообщениями Kafka с ключом `order_id`.

1. **Orders** сохраняет заказ со статусом `NEW` и запись Transactional Outbox одной транзакцией. HTTP получает `201` сразу после сохранения. Фоновый издатель отправляет запрос в `payments.requested`.
2. **Payments** сохраняет запрос в Transactional Inbox и подтверждает Kafka offset после коммита PostgreSQL. У Inbox уникальны `event_id` и `order_id`. Повтор события или повторный запрос для того же заказа считается уже принятым.
3. **Воркер Payments** забирает задачу через `FOR UPDATE SKIP LOCKED`. Условное списание, результат в Inbox и запись в Transactional Outbox фиксируются одной транзакцией. При нехватке средств или отсутствии счёта результатом будет `DECLINED`.
4. **Издатель Payments** отправляет результат в `payments.completed`. Orders переводит заказ из `NEW` в `FINISHED` или `CANCELLED` и затем подтверждает offset. Повтор результата оставляет конечный статус прежним.

## Что происходит при сбое

| Сбой | Восстановление |
| --- | --- |
| Kafka недоступна при публикации | Запись остаётся в Outbox. Издатель повторяет попытку и ставит `published_at` только после подтверждения брокера. |
| Брокер принял событие до сбоя издателя | Если `published_at` ещё не сохранён, издатель повторит отправку с тем же `event_id`. |
| Сбой после коммита БД, до коммита offset | Kafka может доставить событие повторно. В Payments дубль поглощает Inbox, в Orders переход применяется только из `NEW`. |
| Сбой внутри транзакции оплаты | Изменение баланса, результат Inbox и запись Outbox откатываются вместе. Задачу можно обработать повторно. |
| Консьюмер завершился с ошибкой обработки | Offset текущей записи остаётся прежним. Compose перезапускает сервис, консьюмер продолжает с сохранённой позиции группы. |

Доставка событий рассчитана на **at-least-once**, а списание по одному `order_id` действует **effectively exactly once**. Обработанные записи Inbox сохраняются для защиты от поздних дублей. Баланс изменяется одним SQL-запросом. Условие `balance_minor >= amount_minor` проверяется внутри списания, поэтому два параллельных заказа не могут потратить одни и те же деньги.
