// Command render-icon renders the vector icon as PNG and a Windows ICO size set.
package main

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
	"iclipboard/internal/ui"
)

func render(size int) []byte {
	c := software.NewTransparentCanvas()
	c.SetPadded(false)
	icon := canvas.NewImageFromResource(ui.Icon())
	icon.FillMode = canvas.ImageFillContain
	c.SetContent(icon)
	c.Resize(fyne.NewSize(float32(size), float32(size)))
	var data bytes.Buffer
	if err := png.Encode(&data, c.Capture()); err != nil {
		panic(err)
	}
	return data.Bytes()
}

func main() {
	a := test.NewApp()
	defer a.Quit()
	if err := os.WriteFile("internal/ui/assets/icon.png", render(512), 0644); err != nil {
		panic(err)
	}

	sizes := []int{16, 20, 24, 32, 48, 64, 128, 256}
	images := make([][]byte, len(sizes))
	for i, size := range sizes {
		images[i] = render(size)
	}
	var ico bytes.Buffer
	for _, v := range []uint16{0, 1, uint16(len(sizes))} {
		_ = binary.Write(&ico, binary.LittleEndian, v)
	}
	offset := uint32(6 + 16*len(sizes))
	for i, size := range sizes {
		// An ICO dimension of zero denotes 256 pixels.
		ico.Write([]byte{byte(size % 256), byte(size % 256), 0, 0})
		for _, v := range []uint16{1, 32} {
			_ = binary.Write(&ico, binary.LittleEndian, v)
		}
		_ = binary.Write(&ico, binary.LittleEndian, uint32(len(images[i])))
		_ = binary.Write(&ico, binary.LittleEndian, offset)
		offset += uint32(len(images[i]))
	}
	for _, data := range images {
		ico.Write(data)
	}
	if err := os.WriteFile("internal/ui/assets/icon.ico", ico.Bytes(), 0644); err != nil {
		panic(err)
	}
}
