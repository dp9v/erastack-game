package cardset

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	maxPixels = 24_000_000 // decoded size, about 96 MB
	maxSide   = 1000       // stored size
)

// Decoding needs far more memory than the file size, so one at a time.
var decoding = make(chan struct{}, 1)

// saveImage decodes and re-encodes the picture, which drops all metadata, and
// returns its new file name.
func saveImage(data []byte, dir string, n int) (string, error) {
	switch http.DetectContentType(data) {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return "", fail("bad_image")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 {
		return "", fail("bad_image")
	}
	if cfg.Width > maxPixels/cfg.Height {
		return "", fail("image_too_large")
	}
	decoding <- struct{}{}
	defer func() { <-decoding }()
	src, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fail("bad_image")
	}
	img := shrink(src)
	if format == "jpeg" {
		img = orient(img, orientation(data))
	}
	var buf bytes.Buffer
	ext := "jpg"
	if img.Opaque() {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	} else {
		ext = "png"
		err = png.Encode(&buf, img)
	}
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("%d.%s", n, ext)
	return name, os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o600)
}

func shrink(src image.Image) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if long := max(w, h); long > maxSide {
		w, h = max(1, w*maxSide/long), max(1, h*maxSide/long)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

// orient applies the EXIF orientation, which would otherwise be lost and leave
// phone photos lying on their side.
func orient(src *image.RGBA, o int) *image.RGBA {
	if o < 2 || o > 8 {
		return src
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range h {
		for x := range w {
			var dx, dy int
			switch o {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.SetRGBA(dx, dy, src.RGBAAt(x, y))
		}
	}
	return dst
}

// orientation finds the EXIF orientation tag of a JPEG, or returns 1.
func orientation(data []byte) int {
	for i := 2; i+4 <= len(data) && data[i] == 0xFF && data[i+1] != 0xDA; {
		size := int(binary.BigEndian.Uint16(data[i+2:]))
		end := i + 2 + size
		if size < 2 || end > len(data) {
			break
		}
		if seg := data[i+4 : end]; data[i+1] == 0xE1 && bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
			return tiffOrientation(seg[6:])
		}
		i = end
	}
	return 1
}

func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.LittleEndian
	if t[0] == 'M' {
		order = binary.BigEndian
	}
	at := int64(order.Uint32(t[4:]))
	if at+2 > int64(len(t)) {
		return 1
	}
	count := int64(order.Uint16(t[at:]))
	for i := range count {
		e := at + 2 + i*12
		if e+12 > int64(len(t)) {
			break
		}
		if order.Uint16(t[e:]) == 0x0112 {
			return int(order.Uint16(t[e+8:]))
		}
	}
	return 1
}
