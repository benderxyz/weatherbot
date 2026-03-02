# WeatherBot

Телеграм бот для получения прогноза погоды.

## Возможности

- Получение текущей погоды по городу
- Сохранение любимого города
- Простые команды для взаимодействия
- Поддержка русского языка

## Команды бота

- `/start` — начать работу с ботом
- `/weather` — узнать погоду
- `/setcity <город>` — установить город
- `/help` — показать справку

## Стек

- Go 1.21
- PostgreSQL 15
- Telegram Bot API
- OpenWeatherMap API
- Docker & Docker Compose

## Запуск

### Через Docker Compose

1. Скопируй `.env.example` в `.env` и заполни:
```bash
cp .env.example .env
```

2. Получи токен бота у [@BotFather](https://t.me/BotFather)

3. Получи API ключ на [OpenWeatherMap](https://openweathermap.org/api)

4. Запусти бота:
```bash
docker-compose up -d
```

### Локально

1. Установи зависимости:
```bash
go mod download
```

2. Настрой `.env` файл

3. Запусти миграции:
```bash
psql -U postgres -d weatherbot -f migrations/001_init.sql
```

4. Запусти бота:
```bash
go run cmd/bot/main.go
```

## Использование

1. Найди бота в Telegram
2. Отправь `/start`
3. Установи город: `/setcity Москва`
4. Узнай погоду: `/weather`

## Переменные окружения

- `TELEGRAM_BOT_TOKEN` — токен телеграм бота
- `WEATHER_API_KEY` — API ключ OpenWeatherMap
- `WEATHER_API_URL` — URL API (по умолчанию: https://api.openweathermap.org/data/2.5)
- `DB_HOST` — хост базы данных
- `DB_PORT` — порт базы данных
- `DB_USER` — пользователь БД
- `DB_PASSWORD` — пароль БД
- `DB_NAME` — имя базы данных
- `DB_SSLMODE` — SSL режим БД
