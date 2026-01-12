package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"unsafe"

	_ "github.com/joho/godotenv/autoload"
	"github.com/kapitanov/handwriting-bot/internal/access"
	"github.com/kapitanov/handwriting-bot/internal/renderer"
	"github.com/kapitanov/handwriting-bot/internal/tgbot"
	"github.com/spf13/cobra"
	"github.com/veandco/go-sdl2/sdl"
)

func main() {
	rootCmd := &cobra.Command{
		Use:           "gptbot",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.SetContext(hookSigInt())

	rootCmd.AddCommand(printCommand())
	rootCmd.AddCommand(runCommand())

	if err := rootCmd.Execute(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func printCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "print",
		Short: "Print something",
		RunE: func(cmd *cobra.Command, args []string) error {
			return run()
		},
	}

	var text, outputPath string
	cmd.Flags().StringVarP(&text, "text", "t", "Hello, World!", "Text to render")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "output.png", "Output PNG file path")

	_ = cmd.MarkFlagRequired("text")
	_ = cmd.MarkFlagRequired("output")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r, err := renderer.New()
		if err != nil {
			return err
		}
		defer r.Terminate()

		req := renderer.RenderRequest{
			Text:     text,
			Fg:       renderer.Black,
			Bg:       renderer.White,
			MaxWidth: tgbot.MaxImageWidth,
		}
		out, err := r.Render(req)
		if err != nil {
			return err
		}

		err = out.ExportToPNGFile(outputPath)
		if err != nil {
			return err
		}

		slog.Info("an image has been generated", slog.Int("width", out.Width), slog.Int("height", out.Height), slog.String("path", outputPath))
		return nil
	}
	return cmd
}

func runCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run the bot",
		RunE: func(cmd *cobra.Command, args []string) error {
			return run()
		},
	}

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r, err := renderer.New()
		if err != nil {
			return err
		}
		defer r.Terminate()

		token := os.Getenv("TELEGRAM_BOT_TOKEN")
		if token == "" {
			return fmt.Errorf("TELEGRAM_BOT_TOKEN is not set")
		}

		b, err := tgbot.New(tgbot.Config{
			Token:         token,
			AccessChecker: access.New(os.Getenv("TELEGRAM_BOT_ACCESS")),
			Renderer:      r,
		})
		if err != nil {
			return err
		}
		defer b.Stop()

		b.Run(cmd.Context())
		return nil
	}
	return cmd
}

func hookSigInt() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	go func() {
		<-interrupt
		cancel()
	}()
	return ctx
}

const (
	fontPath = "../../assets/test.ttf"
	fontSize = 32
)

func run() (err error) {
	os.Setenv("SDL_VIDEODRIVER", "dummy")

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		log.Fatalf("SDL_Init failed: %v", err)
	}
	defer sdl.Quit()

	// Create a hidden window
	log.Println("CreateWindow...")
	const width, height = 640, 480
	window, err := sdl.CreateWindow(
		"headless",
		sdl.WINDOWPOS_UNDEFINED,
		sdl.WINDOWPOS_UNDEFINED,
		width,
		height,
		sdl.WINDOW_HIDDEN,
	)
	if err != nil {
		log.Fatalf("CreateWindow failed: %v", err)
	}
	defer window.Destroy()

	// Create a software renderer
	renderer, err := sdl.CreateRenderer(
		window,
		-1,
		sdl.RENDERER_SOFTWARE,
	)
	if err != nil {
		log.Fatalf("CreateRenderer failed: %v", err)
	}
	defer renderer.Destroy()

	// Clear screen to red (off-screen)
	renderer.SetDrawColor(255, 0, 0, 255)
	renderer.Clear()
	renderer.Present()

	// Read pixels from renderer
	pixels := make([]byte, width*height*4)
	if err := renderer.ReadPixels(
		nil,
		uint32(sdl.PIXELFORMAT_RGBA32),
		unsafe.Pointer(&pixels[0]),
		width*4,
	); err != nil {
		log.Fatalf("ReadPixels failed: %v", err)
	}

	// Convert to Go image.RGBA
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	i := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: pixels[i+0],
				G: pixels[i+1],
				B: pixels[i+2],
				A: pixels[i+3],
			})
			i += 4
		}
	}

	// Write PNG
	file, err := os.Create("output.png")
	if err != nil {
		log.Fatalf("Create file failed: %v", err)
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		log.Fatalf("PNG encode failed: %v", err)
	}

	log.Println("Saved output.png")
	return nil
}
