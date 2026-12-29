package help

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
)

// Batas piksel, supaya gambar raksasa tidak menghabiskan memori server.
const maxImagePixels = 52_000_000

var errBadImage = errors.New("gambar rusak atau terlalu besar")

// Paling banyak dua gambar diproses bersamaan.
var imageSlots = make(chan struct{}, 2)

// sanitizeImage membuka gambar lalu menyimpannya ulang. Berkas rusak ditolak,
// dan metadata (termasuk lokasi GPS) tidak ikut tersimpan.
func sanitizeImage(data []byte, contentType string) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxImagePixels/cfg.Height {
		return nil, errBadImage
	}

	imageSlots <- struct{}{}
	defer func() { <-imageSlots }()

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errBadImage
	}

	var out bytes.Buffer
	if contentType == "image/png" {
		if err := png.Encode(&out, img); err != nil {
			return nil, err
		}
	} else {
		// Foto HP sering menyimpan arah putar di metadata, jadi diterapkan dulu.
		img = orient(img, jpegOrientation(data))
		for _, quality := range []int{90, 80, 70} {
			out.Reset()
			if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: quality}); err != nil {
				return nil, err
			}
			if out.Len() <= maxImageBytes {
				break
			}
		}
	}
	if out.Len() > maxImageBytes {
		return nil, errBadImage
	}
	return out.Bytes(), nil
}

// jpegOrientation membaca tag Orientation (1 sampai 8) dari EXIF. Bawaannya 1.
func jpegOrientation(data []byte) int {
	for i := 2; i+4 <= len(data) && data[i] == 0xFF; {
		marker := data[i+1]
		size := int(binary.BigEndian.Uint16(data[i+2:]))
		if marker == 0xDA || size < 2 || i+2+size > len(data) {
			break
		}
		seg := data[i+4 : i+2+size]
		if marker == 0xE1 && len(seg) >= 14 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(t []byte) int {
	var order binary.ByteOrder = binary.BigEndian
	if string(t[:2]) == "II" {
		order = binary.LittleEndian
	}
	ifd := int(order.Uint32(t[4:]))
	if ifd < 8 || ifd > len(t)-2 {
		return 1
	}
	count := int(order.Uint16(t[ifd:]))
	for n := range count {
		e := ifd + 2 + n*12
		if e+12 > len(t) {
			break
		}
		if order.Uint16(t[e:]) == 0x0112 {
			if v := int(order.Uint16(t[e+8:])); v >= 1 && v <= 8 {
				return v
			}
			break
		}
	}
	return 1
}

// orient memutar atau membalik gambar sesuai nilai Orientation.
func orient(img image.Image, o int) image.Image {
	if o == 1 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	src := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(src, src.Bounds(), img, b.Min, draw.Src)

	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range h {
		for x := range w {
			dx, dy := x, y
			switch o {
			case 2:
				dx = w - 1 - x
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dy = h - 1 - y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			copy(dst.Pix[dst.PixOffset(dx, dy):][:4], src.Pix[src.PixOffset(x, y):][:4])
		}
	}
	return dst
}
