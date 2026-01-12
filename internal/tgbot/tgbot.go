package tgbot

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/kapitanov/handwriting-bot/internal/access"
	"github.com/kapitanov/handwriting-bot/internal/renderer"
	telebot "gopkg.in/telebot.v4"
	"gopkg.in/telebot.v4/react"
)

// MaxImageWidth is the maximum width of the generated image in pixels.
const MaxImageWidth = 2048

// Config represents configuration for Telegram bot.
type Config struct {
	Token         string             // Telegram bot token.
	AccessChecker access.Checker     // Access checker.
	Renderer      *renderer.Renderer // Text renderer.
}

// Bot represents Telegram bot.
type Bot struct {
	bot      *telebot.Bot
	access   access.Checker
	renderer *renderer.Renderer
}

// New creates new Telegram bot.
func New(cfg Config) (*Bot, error) {
	bot, err := telebot.NewBot(telebot.Settings{
		Token:  cfg.Token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create telegram bot: %w", err)
	}

	slog.Info("connected to telegram", slog.Int64("id", bot.Me.ID), slog.String("username", bot.Me.Username))

	b := &Bot{
		bot:      bot,
		access:   cfg.AccessChecker,
		renderer: cfg.Renderer,
	}

	bot.Handle("/start", b.onStart, b.accessMiddleware)
	bot.Handle(telebot.OnText, b.onText, b.accessMiddleware)
	bot.Handle(telebot.OnForward, b.onForward, b.accessMiddleware)

	return b, nil
}

// Run runs telegram bot in foreground until context is canceled.
func (b *Bot) Run(ctx context.Context) {
	go b.bot.Start()
	defer b.bot.Stop()

	<-ctx.Done()
}

// Stop stops the telegram bot.
func (b *Bot) Stop() {
	_, err := b.bot.Close()
	if err != nil {
		slog.Error("failed to close telegram bot", "error", err)
	}
}

func (b *Bot) accessMiddleware(next telebot.HandlerFunc) telebot.HandlerFunc {
	return func(c telebot.Context) error {
		msg := c.Message()
		if msg == nil {
			return next(c)
		}

		if b.access.CheckAccess(msg.Sender.ID, msg.Sender.Username) {
			return next(c)
		}

		slog.Error("access denied", "username", msg.Sender.Username)

		_, err := b.bot.Reply(msg, "You do not have access to use this bot")
		if err != nil {
			slog.Error("failed to send access denied message", "username", msg.Sender.Username, "msg", msg.ID, "error", err)
		}
		return nil
	}
}

func (b *Bot) onStart(ctx telebot.Context) error {
	msg := ctx.Message()

	_, err := b.bot.Send(msg.Sender, "Welcome to Handwriting-One bot! Send me any text, and I'll convert it into a handwritten-style image for you.")
	if err != nil {
		slog.Error("failed to send welcome message", "username", msg.Sender.Username, "msg", msg.ID, "error", err)
		return err
	}
	return nil
}

func (b *Bot) onText(ctx telebot.Context) error {
	return b.render(ctx)
}

func (b *Bot) onForward(ctx telebot.Context) error {
	return b.render(ctx)
}

func (b *Bot) render(ctx telebot.Context) error {
	text := strings.TrimSpace(ctx.Text())
	if text == "" {
		return nil
	}

	image, err := b.renderer.Render(renderer.RenderRequest{
		Text:     text,
		Fg:       renderer.Black,
		Bg:       renderer.White,
		MaxWidth: MaxImageWidth,
	})
	if err != nil {
		slog.Error("failed to render text", "to", ctx.Recipient().Recipient(), "error", err)
		b.notifyError(ctx)
		return err
	}

	bs, err := image.ExportToPNG()
	if err != nil {
		slog.Error("failed to export image to PNG", "to", ctx.Recipient().Recipient(), "error", err)
		b.notifyError(ctx)
		return err
	}

	slog.Info(
		"image generated",
		slog.String("to", ctx.Recipient().Recipient()),
		slog.String("dim", fmt.Sprintf("%dx%d", image.Width, image.Height)),
		slog.Int("size", len(bs)),
	)

	photo := &telebot.Photo{
		File:   telebot.FromReader(bytes.NewReader(bs)),
		Width:  image.Width,
		Height: image.Height,
	}
	_, err = b.bot.SendAlbum(ctx.Recipient(), telebot.Album{photo})
	if err != nil {
		slog.Error("failed to send image", "to", ctx.Recipient().Recipient(), "error", err)
		b.notifyError(ctx)
		return err
	}

	if ctx.Message() != nil {
		err = b.bot.React(ctx.Recipient(), ctx.Message(), telebot.Reactions{
			Reactions: []telebot.Reaction{
				react.ThumbUp,
			},
			Big: true,
		})
		if err != nil {
			slog.Error("failed to add reaction", "to", ctx.Recipient().Recipient(), "msg", ctx.Message().ID, "error", err)
		}
	}

	slog.Info(
		"image sent",
		slog.String("to", ctx.Recipient().Recipient()),
		slog.String("dim", fmt.Sprintf("%dx%d", image.Width, image.Height)),
		slog.Int("size", len(bs)),
	)

	return nil
}

func (b *Bot) notifyError(ctx telebot.Context) {
	_, sendErr := b.bot.Send(ctx.Recipient(), "Sorry, I couldn't process your request.")
	if sendErr != nil {
		slog.Error("failed to send error message", "to", ctx.Recipient().Recipient(), "error", sendErr)
	}
}
