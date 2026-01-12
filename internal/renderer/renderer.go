package renderer

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

var (
	//go:embed fonts/Caveat-Regular.ttf
	caveatTTF []byte

	imagePadding = 24
	fontSize     = 48

	Black = sdl.Color{R: 0, G: 0, B: 64, A: 255}      // Default text color
	White = sdl.Color{R: 255, G: 255, B: 255, A: 255} // Default background color
)

// Renderer renders text to images using SDL2 and SDL_ttf.
type Renderer struct {
	font *ttf.Font
}

// New creates new Renderer.
func New() (*Renderer, error) {
	if err := os.Setenv("SDL_VIDEODRIVER", "dummy"); err != nil {
		return nil, fmt.Errorf("failed to set SDL_VIDEODRIVER: %w", err)
	}

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		return nil, fmt.Errorf("SDL_Init: %w", err)
	}

	if err := ttf.Init(); err != nil {
		return nil, fmt.Errorf("TTF_Init: %w", err)
	}

	font, err := loadTTF(caveatTTF, fontSize)
	if err != nil {
		return nil, fmt.Errorf("failed to load TTF font: %w", err)
	}

	return &Renderer{font: font}, nil
}

func loadTTF(ttfBytes []byte, size int) (*ttf.Font, error) {
	rw, err := sdl.RWFromMem(ttfBytes)
	if err != nil {
		return nil, fmt.Errorf("SDL_RWFromMem: %w", err)
	}

	f, err := ttf.OpenFontRW(rw, 1 /* freesrc */, size)
	if err != nil {
		return nil, fmt.Errorf("TTF_OpenFontIndexRW: %w", err)
	}

	return f, nil
}

func (r *Renderer) Terminate() {
	r.font.Close()
	ttf.Quit()
	sdl.Quit()
}

// RenderRequest represents a request to render text to an image.
type RenderRequest struct {
	Text     string    // Text to render.
	Fg, Bg   sdl.Color // Foreground and background colors.
	MaxWidth int       // Maximum image width in pixels. 0 means no limit.
}

// Render renders text to an image according to the request.
func (r *Renderer) Render(req RenderRequest) (*Output, error) {
	var (
		textSurface *sdl.Surface
		err         error
	)
	if req.MaxWidth > 0 {
		// SDL_ttf does word-wrapping automatically to this pixel width.
		textSurface, err = r.font.RenderUTF8BlendedWrapped(req.Text, req.Fg, req.MaxWidth)
		if err != nil {
			return nil, fmt.Errorf("TTF_RenderUTF8_Blended_Wrapped: %w", err)
		}
	} else {
		textSurface, err = r.font.RenderUTF8Blended(req.Text, req.Fg)
		if err != nil {
			return nil, fmt.Errorf("TTF_RenderUTF8_Blended: %w", err)
		}
	}

	width, height := int(textSurface.W)+2*imagePadding, int(textSurface.H)+2*imagePadding

	// --- Create a target RGBA32 surface, blit text, export PNG ---
	outSurface, err := sdl.CreateRGBSurfaceWithFormat(0, int32(width), int32(height), 32, uint32(sdl.PIXELFORMAT_RGBA32))
	if err != nil {
		return nil, fmt.Errorf("SDL_CreateRGBSurfaceWithFormat: %w", err)
	}
	defer outSurface.Free()

	// Fill background
	if err := outSurface.FillRect(nil, sdl.MapRGBA(outSurface.Format, req.Bg.R, req.Bg.G, req.Bg.B, req.Bg.A)); err != nil {
		return nil, fmt.Errorf("SDL_FillRect: %w", err)
	}

	dst := sdl.Rect{X: int32(imagePadding), Y: int32(imagePadding), W: textSurface.W, H: textSurface.H}
	if err := textSurface.Blit(nil, outSurface, &dst); err != nil {
		return nil, fmt.Errorf("SDL_BlitSurface: %w", err)
	}

	// Convert SDL surface pixels (RGBA32) -> Go image.RGBA
	if err := outSurface.Lock(); err != nil {
		return nil, fmt.Errorf("SDL_LockSurface: %w", err)
	}
	defer outSurface.Unlock()

	pitch := int(outSurface.Pitch) // bytes per row
	pixels := outSurface.Pixels()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		srcRow := pixels[y*pitch : y*pitch+width*4]
		dstRow := img.Pix[y*img.Stride : y*img.Stride+width*4]
		copy(dstRow, srcRow)
	}

	return &Output{
		Image:  img,
		Width:  width,
		Height: height,
	}, nil
}

// Output represents rendered image output.
type Output struct {
	Image         *image.RGBA
	Width, Height int
}

// ExportToPNG exports the output image to PNG format and returns the bytes.
func (o *Output) ExportToPNG() ([]byte, error) {
	var buff bytes.Buffer
	if err := png.Encode(&buff, o.Image); err != nil {
		return nil, fmt.Errorf("png.Encode(): %w", err)
	}
	return buff.Bytes(), nil
}

// ExportToPNGFile exports the output image to a PNG file with the given filename.
func (o *Output) ExportToPNGFile(filename string) error {
	bs, err := o.ExportToPNG()
	if err != nil {
		return err
	}

	return os.WriteFile(filename, bs, 0644)
}
