package winaudio

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"unsafe"

	"golang.org/x/sys/windows"
)

type iconInfo struct {
	isIcon int32
	hotX   uint32
	hotY   uint32
	mask   uintptr
	color  uintptr
}

type bitmapInfo struct {
	size         uint32
	width        int32
	height       int32
	planes       uint16
	bitCount     uint16
	compression  uint32
	sizeImage    uint32
	xPels        int32
	yPels        int32
	clrUsed      uint32
	clrImportant uint32
	colors       [256]uint32
}

func IconPNG(path string, size int) ([]byte, error) {
	if size < 8 || size > 256 {
		return nil, fmt.Errorf("icon size %d", size)
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	var hicon uintptr
	var id uint32
	n, _, _ := procPrivateExtractIcons.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(size), uintptr(size),
		uintptr(unsafe.Pointer(&hicon)), uintptr(unsafe.Pointer(&id)), 1, 0)
	if n == 0 || uint32(n) == 0xFFFFFFFF || hicon == 0 {
		return nil, errors.New("the file has no icon")
	}
	defer procDestroyIcon.Call(hicon)
	var ii iconInfo
	if r, _, _ := procGetIconInfo.Call(hicon, uintptr(unsafe.Pointer(&ii))); r == 0 {
		return nil, errors.New("the icon cannot be read")
	}
	if ii.mask != 0 {
		defer procDeleteObject.Call(ii.mask)
	}
	if ii.color == 0 {
		return nil, errors.New("the icon has no colours")
	}
	defer procDeleteObject.Call(ii.color)
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return nil, errors.New("no screen to read the icon on")
	}
	defer procReleaseDC.Call(0, hdc)
	pix, err := dibits(hdc, ii.color, size)
	if err != nil {
		return nil, err
	}
	alpha := false
	for i := 3; i < len(pix); i += 4 {
		if pix[i] != 0 {
			alpha = true
			break
		}
	}
	var mask []byte
	if !alpha && ii.mask != 0 {
		mask, _ = dibits(hdc, ii.mask, size)
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for i := 0; i < size*size; i++ {
		b, g, r, a := pix[4*i], pix[4*i+1], pix[4*i+2], pix[4*i+3]
		if !alpha {
			a = 255
			if mask != nil && mask[4*i] != 0 {
				a = 0
			}
		}
		img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2], img.Pix[4*i+3] = r, g, b, a
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func dibits(hdc, bmp uintptr, size int) ([]byte, error) {
	bi := bitmapInfo{width: int32(size), height: -int32(size), planes: 1, bitCount: 32}
	bi.size = 40
	pix := make([]byte, size*size*4)
	r, _, _ := procGetDIBits.Call(hdc, bmp, 0, uintptr(size), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&bi)), 0)
	if r == 0 {
		return nil, errors.New("the icon pixels cannot be read")
	}
	return pix, nil
}
