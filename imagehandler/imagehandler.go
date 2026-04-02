package imagehandler

import (
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const maxDimension = 5000

var imagePathRe = regexp.MustCompile(`/(\d+)x(\d+)\.(jpg|jpeg|png|webp)$`)

// ParsePath parses a URL path like "/1000x100.jpg" and returns width, height, format.
func ParsePath(path string) (width, height int, format string, ok bool) {
	m := imagePathRe.FindStringSubmatch(path)
	if m == nil {
		return 0, 0, "", false
	}
	w, _ := strconv.Atoi(m[1])
	h, _ := strconv.Atoi(m[2])
	if w <= 0 || h <= 0 || w > maxDimension || h > maxDimension {
		return 0, 0, "", false
	}
	return w, h, m[3], true
}

// Handle writes an image response for paths like "/1000x100.jpg".
func Handle(w http.ResponseWriter, r *http.Request) {
	width, height, format, ok := ParsePath(r.URL.Path)
	if !ok {
		http.Error(w, "invalid image path: use /{width}x{height}.{jpg|png|webp}", http.StatusBadRequest)
		return
	}

	// Echo request headers as X-Echo-* (same behaviour as echo handler).
	for name, values := range r.Header {
		lower := strings.ToLower(name)
		if lower == "connection" || lower == "te" || lower == "trailers" ||
			lower == "transfer-encoding" || lower == "upgrade" ||
			lower == "proxy-authorization" || lower == "proxy-authenticate" {
			continue
		}
		for _, v := range values {
			w.Header().Add("X-Echo-"+name, v)
		}
	}
	w.Header().Set("X-Echo-Method", r.Method)
	w.Header().Set("X-Echo-Path", r.URL.Path)
	w.Header().Set("X-Echo-Query", r.URL.RawQuery)

	// Inject query params as response headers.
	for k, vals := range r.URL.Query() {
		w.Header().Set(k, strings.Join(vals, ", "))
	}

	img := generateCheckerboard(width, height)

	switch format {
	case "jpg", "jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
		jpeg.Encode(w, img, &jpeg.Options{Quality: 85}) //nolint:errcheck
	case "png", "webp":
		// webp encoding requires a CGo library; serve PNG for both png and webp requests.
		w.Header().Set("Content-Type", "image/png")
		png.Encode(w, img) //nolint:errcheck
	}
}

// generateCheckerboard creates a gray checkerboard placeholder image.
func generateCheckerboard(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	light := image.NewUniform(color.RGBA{204, 204, 204, 255})
	dark := image.NewUniform(color.RGBA{153, 153, 153, 255})
	const cellSize = 20
	for y := 0; y < height; y += cellSize {
		for x := 0; x < width; x += cellSize {
			r := image.Rect(x, y, min(x+cellSize, width), min(y+cellSize, height))
			src := light
			if (x/cellSize+y/cellSize)%2 != 0 {
				src = dark
			}
			draw.Draw(img, r, src, image.Point{}, draw.Src)
		}
	}
	return img
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
