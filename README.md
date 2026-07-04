# email-sender

Сервис email-рассылок с гарантированной доставкой через Transactional Outbox. Pet-проект для практики с паттернами надёжной доставки и observability.

## Стек

- Go 1.25, chi, slog
- PostgreSQL 16, pgx/v5
- MailHog (локальный SMTP)
- Prometheus + Grafana
- Docker Compose

## Как работает

1. Создаёшь кампанию через API, добавляешь получателей
2. Запускаешь кампанию — в одной транзакции создаются `messages` и запись в `outbox`
3. **Relay worker** читает outbox, помечает обработанными
4. **Sender workers** (пул) разбирают pending-письма, шлют через SMTP с rate limiter
5. Статус каждого письма: `pending → sending → sent | failed | dead_letter`
6. Prometheus собирает метрики, Grafana рисует дашборд

## Запуск

```bash
make docker-up
curl http://localhost:8082/health
```

Письма видно в MailHog: http://localhost:8025
Метрики: http://localhost:8082/metrics
Prometheus: http://localhost:9090
Grafana: http://localhost:3000 (admin/admin)

## API

```bash
# Создать кампанию
curl -X POST http://localhost:8082/campaigns \
  -H "Content-Type: application/json" \
  -d '{"name":"test","subject":"Hello","body":"<h1>Hi!</h1>"}'

# Добавить получателей
curl -X POST http://localhost:8082/campaigns/1/recipients \
  -H "Content-Type: application/json" \
  -d '{"recipients":[{"email":"user1@test.com","name":"User 1"},{"email":"user2@test.com","name":"User 2"}]}'

# Запустить рассылку
curl -X POST http://localhost:8082/campaigns/1/start

# Статистика
curl http://localhost:8082/campaigns/1/stats
```
