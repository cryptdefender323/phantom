package screen


import (
	"bytes"
	"image"
	"image/png"

	"log"
	screen "github.com/kbinani/screenshot"
)

func Screenshot() []byte {
	return WindowsCapture()
}

func WindowsCapture() []byte {
	nDisplays := screen.NumActiveDisplays()

	var all image.Rectangle = image.Rect(0, 0, 0, 0)

	for i := 0; i < nDisplays; i++ {
		rect := screen.GetDisplayBounds(i)
		all = rect.Union(all)
	}
	img, err := screen.Capture(all.Min.X, all.Min.Y, all.Dx(), all.Dy())

	if err != nil {
		log.Printf("Error Capture: %s", err)
	}

	var buf bytes.Buffer
	if err != nil {
		log.Println("Capture Error")
		return buf.Bytes()
	}

	png.Encode(&buf, img)
	return buf.Bytes()
}
