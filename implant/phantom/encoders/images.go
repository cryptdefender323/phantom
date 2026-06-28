package encoders


import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
)

const (
	immutableAlpha = 255

	bytesPerPixel = 3
)

type PNGEncoder struct{}

func (p PNGEncoder) Encode(data []byte) ([]byte, error) {
	img := imageFromBytes(data)
	encoder := &png.Encoder{
		CompressionLevel: png.NoCompression,
	}
	var buf bytes.Buffer
	encoder.Encode(&buf, img)
	return buf.Bytes(), nil
}

func (p PNGEncoder) Decode(data []byte) ([]byte, error) {
	buf := bytes.NewBuffer(data)
	img, err := png.Decode(buf)
	if err != nil {
		return nil, err
	}
	return bytesFromImage(img), nil
}

func imageFromBytes(data []byte) image.Image {

	data = bytes.Replace(data, []byte{0x1}, []byte{0x1, 0x1, 0x1}, -1)
	data = bytes.Replace(data, []byte{0x0}, []byte{0x1, 0x0, 0x1}, -1)

	nearestSquareRoot := math.Sqrt(float64(len(data)/bytesPerPixel)) + 1
	width := int(nearestSquareRoot)
	height := int(nearestSquareRoot)
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	b := bytes.NewBuffer(data)
	for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			w := b.Next(bytesPerPixel)
			if len(w) < bytesPerPixel {
				padding := []byte(strings.Repeat(string(rune(0)), bytesPerPixel))
				w = append(w, padding...)
			}
			img.Set(x, y, color.NRGBA{
				R: w[0],
				G: w[1],
				B: w[2],
				A: immutableAlpha,
			})
		}
	}
	return img
}

func bytesFromImage(img image.Image) []byte {
	data := new(bytes.Buffer)
	for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			r, g, b, _ := img.At(x, y).RGBA()
			data.WriteByte(byte(r))
			data.WriteByte(byte(g))
			data.WriteByte(byte(b))
		}
	}

	buf := bytes.Trim(data.Bytes(), "\x00")

	buf = bytes.Replace(buf, []byte{0x1, 0x1, 0x1}, []byte{0x1}, -1)
	buf = bytes.Replace(buf, []byte{0x1, 0x0, 0x1}, []byte{0x0}, -1)

	return buf
}
