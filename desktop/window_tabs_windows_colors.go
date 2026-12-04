//go:build windows

package main

import (
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// rgb is a color the app draws with.
type rgb struct{ r, g, b uint8 }

func (color rgb) ref() w32.COLORREF {
	return w32.COLORREF(uint32(color.r) | uint32(color.g)<<8 | uint32(color.b)<<16)
}

// over is the color with another laid over it at an alpha of 255.
func (color rgb) over(top rgb, alpha int) rgb {
	mix := func(under, over uint8) uint8 { return uint8((int(under)*(255-alpha) + int(over)*alpha + 127) / 255) }
	return rgb{mix(color.r, top.r), mix(color.g, top.g), mix(color.b, top.b)}
}

// cssColor reads a page's color — #rgb, #rrggbb, rgb() or rgba() — or gives
// the fallback; a see-through one is laid over white.
func cssColor(text string, fallback rgb) rgb {
	return cssColorOn(text, rgb{0xff, 0xff, 0xff}, fallback)
}

// cssColorOn reads a page's color as cssColor does, a see-through one laid
// over the color under it.
func cssColorOn(text string, under, fallback rgb) rgb {
	text = strings.TrimSpace(strings.ToLower(text))
	if hex, ok := strings.CutPrefix(text, "#"); ok {
		// #rgba and #rrggbbaa (as a built page's styles write a see-through
		// color) keep their alpha.
		if len(hex) == 3 || len(hex) == 4 {
			long := []byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]}
			if len(hex) == 4 {
				long = append(long, hex[3], hex[3])
			}
			hex = string(long)
		}
		value, err := strconv.ParseUint(hex, 16, 32)
		if err != nil || (len(hex) != 6 && len(hex) != 8) {
			return fallback
		}
		if len(hex) == 8 {
			return under.over(rgb{uint8(value >> 24), uint8(value >> 16), uint8(value >> 8)}, int(value&0xff))
		}
		return rgb{uint8(value >> 16), uint8(value >> 8), uint8(value)}
	}
	open, close := strings.IndexByte(text, '('), strings.LastIndexByte(text, ')')
	if !strings.HasPrefix(text, "rgb") || open < 0 || close <= open {
		return fallback
	}
	parts := strings.FieldsFunc(text[open+1:close], func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
	if len(parts) < 3 {
		return fallback
	}
	var channels [3]uint8
	for index := range channels {
		value, err := strconv.ParseFloat(parts[index], 64)
		if err != nil {
			return fallback
		}
		channels[index] = uint8(min(255, max(0, value)))
	}
	color := rgb{channels[0], channels[1], channels[2]}
	if len(parts) > 3 {
		alpha, err := strconv.ParseFloat(strings.TrimSuffix(parts[3], "%"), 64)
		if err == nil && strings.HasSuffix(parts[3], "%") {
			alpha /= 100
		}
		if err == nil && alpha < 1 {
			return under.over(color, int(alpha*255))
		}
	}
	return color
}
