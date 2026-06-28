package screen


import (
	"bytes"
	"image/png"

	"log"
	screen "github.com/kbinani/screenshot"
)

func Screenshot() []byte {
	return LinuxCapture()
}

func LinuxCapture() []byte {
	nDisplays := screen.NumActiveDisplays()

	var height, width int = 0, 0
	for i := 0; i < nDisplays; i++ {
		rect := screen.GetDisplayBounds(i)
		if rect.Dy() > height {
			height = rect.Dy()
		}
		width += rect.Dx()
	}
	img, err := screen.Capture(0, 0, width, height)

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
