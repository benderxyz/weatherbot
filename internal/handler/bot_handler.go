package handler

import (
	"context"
	"fmt"
	"log"

	"github.com/benderxyz/weatherbot/internal/model"
	"github.com/benderxyz/weatherbot/internal/repository"
	"github.com/benderxyz/weatherbot/internal/service"
	tele "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type BotHandler struct {
	bot            *tele.BotAPI
	userRepo       *repository.UserRepository
	weatherService *service.WeatherService
}

func NewBotHandler(bot *tele.BotAPI, userRepo *repository.UserRepository, weatherService *service.WeatherService) *BotHandler {
	return &BotHandler{
		bot:            bot,
		userRepo:       userRepo,
		weatherService: weatherService,
	}
}

func (h *BotHandler) HandleUpdate(update tele.Update) {
	if update.Message == nil {
		return
	}

	ctx := context.Background()

	switch update.Message.Command() {
	case "start":
		h.handleStart(ctx, update.Message)
	case "weather":
		h.handleWeather(ctx, update.Message)
	case "setcity":
		h.handleSetCity(ctx, update.Message)
	case "help":
		h.handleHelp(ctx, update.Message)
	default:
		h.handleWeather(ctx, update.Message)
	}
}

func (h *BotHandler) handleStart(ctx context.Context, message *tele.Message) {
	user := &model.User{
		ChatID:   message.Chat.ID,
		Username: message.From.UserName,
	}

	if err := h.userRepo.Upsert(ctx, user); err != nil {
		log.Printf("Failed to save user: %v", err)
	}

	text := "Привет! Я бот для прогноза погоды.\n\n" +
		"Используй /setcity <город> чтобы установить свой город.\n" +
		"Используй /weather чтобы узнать погоду.\n\n" +
		"Используй /help для списка команд."

	msg := tele.NewMessage(message.Chat.ID, text)
	h.bot.Send(msg)
}

func (h *BotHandler) handleWeather(ctx context.Context, message *tele.Message) {
	user, err := h.userRepo.GetByChatID(ctx, message.Chat.ID)
	if err != nil || user.City == "" {
		text := "Сначала установи город командой /setcity <город>"
		msg := tele.NewMessage(message.Chat.ID, text)
		h.bot.Send(msg)
		return
	}

	weather, err := h.weatherService.GetWeather(user.City)
	if err != nil {
		text := fmt.Sprintf("Не удалось получить погоду: %v", err)
		msg := tele.NewMessage(message.Chat.ID, text)
		h.bot.Send(msg)
		return
	}

	text := fmt.Sprintf("Погода в городе %s:\n\n"+
		"🌡 Температура: %.1f°C\n"+
		"🤔 Ощущается как: %.1f°C\n"+
		"💧 Влажность: %d%%\n"+
		"💨 Ветер: %.1f м/с\n"+
		"☁️ %s",
		weather.City, weather.Temp, weather.FeelsLike,
		weather.Humidity, weather.WindSpeed, weather.Description)

	msg := tele.NewMessage(message.Chat.ID, text)
	h.bot.Send(msg)
}

func (h *BotHandler) handleSetCity(ctx context.Context, message *tele.Message) {
	args := message.CommandArguments()
	if args == "" {
		text := "Используй: /setcity <город>\nНапример: /setcity Москва"
		msg := tele.NewMessage(message.Chat.ID, text)
		h.bot.Send(msg)
		return
	}

	if err := h.userRepo.UpdateCity(ctx, message.Chat.ID, args); err != nil {
		text := fmt.Sprintf("Не удалось сохранить город: %v", err)
		msg := tele.NewMessage(message.Chat.ID, text)
		h.bot.Send(msg)
		return
	}

	text := fmt.Sprintf("Город %s установлен! Теперь можешь узнать погоду командой /weather", args)
	msg := tele.NewMessage(message.Chat.ID, text)
	h.bot.Send(msg)
}

func (h *BotHandler) handleHelp(ctx context.Context, message *tele.Message) {
	text := "Доступные команды:\n\n" +
		"/start - начать работу с ботом\n" +
		"/weather - узнать погоду\n" +
		"/setcity <город> - установить город\n" +
		"/help - показать эту справку"

	msg := tele.NewMessage(message.Chat.ID, text)
	h.bot.Send(msg)
}
