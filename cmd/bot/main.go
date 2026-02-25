package main

import (
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	tele "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/benderxyz/weatherbot/internal/config"
	"github.com/benderxyz/weatherbot/internal/handler"
	"github.com/benderxyz/weatherbot/internal/repository"
	"github.com/benderxyz/weatherbot/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if cfg.Telegram.BotToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}

	if cfg.Weather.APIKey == "" {
		log.Fatal("WEATHER_API_KEY is required")
	}

	db, err := sql.Open("postgres", cfg.Database.DSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	bot, err := tele.NewBotAPI(cfg.Telegram.BotToken)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	userRepo := repository.NewUserRepository(db)
	weatherService := service.NewWeatherService(cfg.Weather)
	botHandler := handler.NewBotHandler(bot, userRepo, weatherService)

	u := tele.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for update := range updates {
			botHandler.HandleUpdate(update)
		}
	}()

	log.Println("Bot started")
	<-quit
	log.Println("Bot stopped")
}
