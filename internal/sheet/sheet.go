// Package sheet lays drawings and words out on one picture, to look at them.
package sheet

import (
	"image"

	"github.com/HaleLinux/brand"
	"github.com/HaleLinux/brand/draw"
	"github.com/HaleLinux/brand/typeset"
)

// Sheet is a picture that is being laid out.
type Sheet struct{ c *draw.Canvas }

// New returns a sheet filled with a colour.
func New(w, h int, back brand.Color) *Sheet {
	s := &Sheet{draw.NewCanvas(w, h)}
	s.Box(0, 0, float64(w), float64(h), back)
	return s
}

// Box fills a rectangle.
func (s *Sheet) Box(x, y, w, h float64, c brand.Color) { s.Path(draw.Rect(x, y, w, h), 1, 0, 0, c) }

// Path draws an outline, scaled and moved.
func (s *Sheet) Path(p draw.Path, scale, x, y float64, c brand.Color) {
	s.fill(p.Transform(scale, x, y), func(int) ([3]float64, float64) { return c.Linear(), c.Alpha() })
}

// Shade draws an outline, moved, with a colour for each of its points. What shines through is mixed
// the way programs mix the parts of an SVG file, not as light.
func (s *Sheet) Shade(p draw.Path, x, y float64, at func(x, y float64) brand.Color) {
	s.fill(p.Transform(1, x, y), func(i int) ([3]float64, float64) {
		c := at(float64(i%s.c.W)+.5-x, float64(i/s.c.W)+.5-y)
		l := c.Linear()
		if a := c.Alpha(); a < 1 {
			for j := range l {
				under := brand.FromLinear(float64(s.c.Pix[i][j]))
				l[j] = brand.ToLinear(under + (brand.FromLinear(l[j])-under)*a)
			}
		}
		return l, 1
	})
}

// fill asks at for the light and the opacity of every pixel inside the path.
func (s *Sheet) fill(p draw.Path, at func(i int) ([3]float64, float64)) {
	lo, hi, ok := p.Bounds()
	if !ok {
		return
	}
	x0, y0 := max(0, int(lo.X)), max(0, int(lo.Y))
	x1, y1 := min(s.c.W, int(hi.X)+1), min(s.c.H, int(hi.Y)+1)
	if x1 <= x0 || y1 <= y0 {
		return
	}
	m := draw.NewMask(x1-x0, y1-y0)
	m.Fill(p.Transform(1, float64(-x0), float64(-y0)))
	for i, a := range m.A {
		if a != 0 {
			k := (y0+i/m.W)*s.c.W + x0 + i%m.W
			l, alpha := at(k)
			s.c.Over(k, l, float64(a)*alpha)
		}
	}
}

// Text writes a line with its baseline at y and returns its width.
func (s *Sheet) Text(st typeset.Style, x, y float64, words string, c brand.Color) (float64, error) {
	p, w, err := st.Line(words)
	if err == nil {
		s.Path(p, 1, x, y, c)
	}
	return w, err
}

// Image returns the picture.
func (s *Sheet) Image() *image.NRGBA { return s.c.Image() }
