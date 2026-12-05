// tools/gen_icon.go — run once: go run tools/gen_icon.go
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func main() {
	const size = 256
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	bg := color.RGBA{24, 18, 43, 255}      // Deep midnight indigo
	moon := color.RGBA{253, 230, 138, 255} // Warm pastel gold
	star1 := color.RGBA{244, 114, 182, 255}
	star2 := color.RGBA{196, 181, 253, 255}

	cx, cy, r := 128.0, 128.0, 112.0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			dist := math.Hypot(dx, dy)
			if dist > r {
				continue // transparent corners
			}
			col := bg

			// Crescent moon: inside main circle, outside offset circle
			dMain := math.Hypot(float64(x)-118, float64(y)-128)
			dCut := math.Hypot(float64(x)-148, float64(y)-114)
			if dMain < 62 && dCut > 52 {
				col = moon
			}

			// Two glowing stars
			if math.Abs(float64(x)-175)+math.Abs(float64(y)-82) < 9 {
				col = star1
			}
			if math.Abs(float64(x)-165)+math.Abs(float64(y)-158) < 7 {
				col = star2
			}
			img.Set(x, y, col)
		}
	}

	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, img)
	_ = os.MkdirAll("installer/assets", 0755)
	_ = os.WriteFile("installer/assets/goodnight.png", pngBuf.Bytes(), 0644)

	// Wrap PNG inside a valid single-entry Windows .ico file
	var ico bytes.Buffer
	_ = binary.Write(&ico, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // type: 1 = icon
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // count: 1 image
	ico.WriteByte(0)                                       // width: 0 = 256px
	ico.WriteByte(0)                                       // height: 0 = 256px
	ico.WriteByte(0)                                       // color count
	ico.WriteByte(0)                                       // reserved
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // planes
	_ = binary.Write(&ico, binary.LittleEndian, uint16(32))
	_ = binary.Write(&ico, binary.LittleEndian, uint32(pngBuf.Len()))
	_ = binary.Write(&ico, binary.LittleEndian, uint32(22)) // offset (6 + 16)
	ico.Write(pngBuf.Bytes())

	_ = os.WriteFile("installer/assets/goodnight.ico", ico.Bytes(), 0644)
}