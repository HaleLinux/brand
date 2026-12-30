package icons

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/HaleLinux/brand"
	"github.com/HaleLinux/brand/draw"
	"github.com/HaleLinux/brand/ring"
)

// The coloured icons of the desktops Tan, Ada and Pano: tiles for the programs of the system and
// drawn folders. They are laid out on a grid of 48 and have colours of their own, so that KDE leaves
// them alone when it paints the lines with the colours of the scheme.

// paint is an even colour or a gradient from one point to another.
type paint struct {
	from, to       brand.Color
	x1, y1, x2, y2 float64
}

func plain(c brand.Color) paint { return paint{from: c, to: c} }

func (p paint) even() bool { return p.from == p.to }

// at is the colour at a point.
func (p paint) at(x, y float64) brand.Color {
	if p.even() {
		return p.from
	}
	dx, dy := p.x2-p.x1, p.y2-p.y1
	t := max(0, min(1, ((x-p.x1)*dx+(y-p.y1)*dy)/(dx*dx+dy*dy)))
	m := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t + .5) }
	return brand.Color{R: m(p.from.R, p.to.R), G: m(p.from.G, p.to.G), B: m(p.from.B, p.to.B), A: m(p.from.A, p.to.A)}
}

// layer is one shape of a coloured icon: a path, scaled and then moved, filled or drawn with a pen.
type layer struct {
	d           string
	pen         float64 // in units of the path; 0 fills it
	scale, x, y float64
	paint       paint
}

func area(d string, p paint) layer { return layer{d: d, scale: 1, paint: p} }

// tile is one program in tiles.txt.
type tile struct {
	glyph      string
	upper      brand.Color // Ada: the gradient and the glyph
	lower, ink brand.Color
	flat       brand.Color // Pano
	loud       bool        // Tan: lies in the accent
	from       int         // the smallest size with a tile; below it the lines are shown
	names      []string
}

func color(s string) brand.Color {
	c, err := brand.ParseColor("#" + s)
	if err != nil {
		panic(err) // written in this program or checked by readTiles
	}
	return c
}

// faded is the colour with another opacity.
func faded(c brand.Color, alpha float64) brand.Color {
	c.A = uint8(255*alpha + .5)
	return c
}

var white = brand.Color{R: 255, G: 255, B: 255, A: 255}

// readTiles reads tiles.txt and the glyphs it uses.
func readTiles(lines map[string][]part) (tiles []tile, glyphs map[string][]part, err error) {
	glyphs = map[string][]part{"memo": lines["memo"]}
	b, err := files.ReadFile("glyphs.txt")
	if err != nil {
		return nil, nil, err
	}
	for i, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		if err := read(glyphs, l); err != nil {
			return nil, nil, fmt.Errorf("glyphs.txt:%d: %w", i+1, err)
		}
	}
	if b, err = files.ReadFile("tiles.txt"); err != nil {
		return nil, nil, err
	}
	for i, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		t, err := readTile(l)
		if err == nil && glyphs[t.glyph] == nil {
			err = fmt.Errorf("there is no glyph %q", t.glyph)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("tiles.txt:%d: %w", i+1, err)
		}
		tiles = append(tiles, t)
	}
	return tiles, glyphs, nil
}

func readTile(line string) (t tile, err error) {
	f := strings.Split(line, "|")
	if len(f) != 5 {
		return t, fmt.Errorf("%d columns instead of 5", len(f))
	}
	parse := func(s string) (c brand.Color) {
		if _, e := strconv.ParseUint(s, 16, 32); e != nil || len(s) != 6 {
			err = fmt.Errorf("%q is not a colour", s)
			return c
		}
		return color(s)
	}
	name, late := strings.CutSuffix(strings.TrimSpace(f[0]), "*")
	t = tile{glyph: name, ink: white, from: 22, names: strings.Fields(f[4])}
	if late {
		t.from = 32
	}
	switch c := strings.Fields(f[1]); len(c) {
	case 3:
		t.ink = parse(c[2])
		fallthrough
	case 2:
		t.upper, t.lower = parse(c[0]), parse(c[1])
	default:
		return t, fmt.Errorf("ada has %d colours", len(c))
	}
	t.flat = parse(strings.TrimSpace(f[2]))
	switch strings.TrimSpace(f[3]) {
	case "loud":
		t.loud = true
	case "quiet":
	default:
		return t, fmt.Errorf("%q is neither loud nor quiet", f[3])
	}
	if len(t.names) == 0 {
		return t, fmt.Errorf("no names")
	}
	return t, err
}

// style is what the coloured icons of one desktop have in common.
type style struct {
	id    string
	shape func(m, r float64) string // outline of a tile with the margin m
	round float64                   // corner as a part of the width
	glyph map[int]float64           // size of the glyph in pixels, for each size of the icon
	line  float64                   // weight of its lines on the grid of 24, at the largest size
}

var styles = map[string]style{
	"tan":  {"tan", circleTile, .5, map[int]float64{16: 10, 22: 12.5, 32: 17, 64: 30}, 1.75},
	"ada":  {"ada", squircle, .27, map[int]float64{16: 11, 22: 14, 32: 18.500, 64: 33}, 1.8},
	"pano": {"pano", boxTile, .2, map[int]float64{16: 12, 22: 15, 32: 20, 64: 36}, 1.9},
}

// margin of a tile in pixels.
var margin = map[int]float64{16: 0, 22: .5, 32: 1, 64: 3}

func circleTile(m, _ float64) string { return ring.Circle(24, 24, 24-m) }

func boxTile(m, r float64) string {
	return expand(fmt.Sprintf("[%s %[1]s %s %[2]s %s]", ring.Num(m), ring.Num(48-2*m), ring.Num(r)))
}

// squircle is a square whose corners swell into its sides instead of beginning at a point.
func squircle(m, r float64) string {
	e := r * 1.45
	a, b, k := m, 48-m, e*.24
	var out strings.Builder
	for _, c := range []struct {
		command string
		at      []float64
	}{
		{"M", []float64{a + e, a}},
		{"H", []float64{b - e}}, {"C", []float64{b - k, a, b, a + k, b, a + e}},
		{"V", []float64{b - e}}, {"C", []float64{b, b - k, b - k, b, b - e, b}},
		{"H", []float64{a + e}}, {"C", []float64{a + k, b, a, b - k, a, b - e}},
		{"V", []float64{a + e}}, {"C", []float64{a, a + k, a + k, a, a + e, a}},
	} {
		out.WriteString(c.command)
		for i, v := range c.at {
			if i > 0 {
				out.WriteByte(' ')
			}
			out.WriteString(ring.Num(v))
		}
	}
	return out.String() + "Z"
}

// put lays a drawing of the grid of 24 over the icon: size and middle on the grid of 48, the pen in
// pixels of an icon of px.
func put(parts []part, size, x, y, pen float64, px int, main, accent paint) (out []layer) {
	k := size / 24
	for _, p := range parts {
		r := roles[p.kind]
		c := main
		if r.class == "Accent" {
			c = accent
		}
		c.from, c.to = faded(c.from, c.from.Alpha()*r.alpha), faded(c.to, c.to.Alpha()*r.alpha)
		l := layer{d: p.d, scale: k, x: x - size/2, y: y - size/2, paint: c}
		if !r.filled {
			l.pen = pen * 48 / float64(px) / k
		}
		out = append(out, l)
	}
	return out
}

// Tan is quiet: a disc of plum or peach. Its colours by night and by day.
type tanColors struct{ disc, edge, glyph, accent, on, back, front, tab, mark brand.Color }

var tanNight = tanColors{
	disc: color("3C283B"), edge: faded(color("FFDCD2"), .16), glyph: color("FBEFEA"), accent: color("FFA98C"), on: color("3B0F14"),
	back: color("54354A"), front: color("6E4A60"), tab: color("FFA98C"), mark: color("FFE3D6"),
}

var tanDay = tanColors{
	disc: color("FFE1CF"), edge: faded(color("7E2A48"), .16), glyph: color("34101F"), accent: color("A92D4C"), on: white,
	back: color("E9A386"), front: color("FFD3BD"), tab: color("A92D4C"), mark: color("7E2A48"),
}

func (t Theme) tan() tanColors {
	if t.Dark {
		return tanNight
	}
	return tanDay
}

// tile draws the icon of a program for one size.
func (t Theme) tile(i tile, glyph []part, px int) (out []layer) {
	s := styles[t.style]
	unit := 48 / float64(px) // one pixel
	m := margin[px] * unit
	width := 48 - 2*m
	outline := s.shape(m, s.round*width)
	size := s.glyph[px] * unit
	pen := s.line * s.glyph[px] / 24
	if px < 64 {
		pen = max(1.35, pen*1.12)
	}
	y := 24.0
	if i.glyph == "center" || i.glyph == "installer" {
		size *= .94 // the horizon is as wide as the grid
	} else if i.glyph == "memo" {
		size *= 1.14 // the ring leaves a margin
	}
	switch t.style {
	case "ada":
		out = append(out, area(outline, paint{i.upper, i.lower, 24 - .18*width, m, 24 + .18*width, 48 - m}))
		inner := s.shape(m+unit/2, s.round*width-unit/2)
		out = append(out,
			layer{inner, unit, 1, 0, 0, paint{faded(white, .55), faded(white, .02), 24, m, 24, m + .4*width}},
			layer{inner, unit, 1, 0, 0, paint{faded(brand.Color{}, 0), faded(brand.Color{}, .20), 24, 48 - m - .3*width, 24, 48 - m}})
		return append(out, put(glyph, size, 24, y, pen, px, plain(i.ink), plain(i.ink))...)
	case "pano":
		out = append(out, area(outline, plain(i.flat)))
		return append(out, put(glyph, size, 24, y, pen, px, plain(white), plain(white))...)
	}
	c := t.tan()
	if i.loud {
		out = append(out, area(outline, plain(c.accent)))
		if t.Dark {
			pen *= 1.1 // dark lines on light look thinner
		}
		return append(out, put(glyph, size, 24, y, pen, px, plain(c.on), plain(c.on))...)
	}
	out = append(out, area(outline, plain(c.disc)), layer{s.shape(m+unit/2, 0), unit, 1, 0, 0, plain(c.edge)})
	return append(out, put(glyph, size, 24, y, pen, px, plain(c.glyph), plain(c.accent))...)
}

// The folder: its back with the tab, and the front that carries the sign. open is a front that is
// folded down.
const (
	folderBack   = "M3 12.500a4.500 4.500 0 0 1 4.500-4.500h9.300c1.300 0 2.500.5 3.400 1.400l3.300 3.300c.5.5 1.100.7 1.800.7H40.500A4.500 4.500 0 0 1 45 17.900V36a4.500 4.500 0 0 1-4.500 4.500h-33A4.500 4.500 0 0 1 3 36z"
	folderFront  = "M3 22a4.500 4.500 0 0 1 4.500-4.500h33A4.500 4.500 0 0 1 45 22v14.500a4.500 4.500 0 0 1-4.500 4.500h-33A4.500 4.500 0 0 1 3 36.500z"
	folderBehind = "M3 12.500a4.500 4.500 0 0 1 4.500-4.500h9.300c1.300 0 2.500.5 3.400 1.400l3.300 3.300c.5.5 1.100.7 1.800.7H36.500A4.500 4.500 0 0 1 41 17.900V37H3z"
	folderOpen   = "M8.900 25.200a4.500 4.500 0 0 1 4.300-3.200h30.300a3 3 0 0 1 2.900 3.900l-3.700 11.900a4.500 4.500 0 0 1-4.300 3.200H7a4 4 0 0 1-4-4z"
	folderLight  = "M5 19.200a3.800 3.800 0 0 1 2.500-.9h33a3.800 3.800 0 0 1 2.500.9"
)

// folder draws a folder with the sign that the folder of the lines has.
func (t Theme) folder(name string, lines []part, px int) (out []layer) {
	unit := 48 / float64(px)
	back, front := folderBack, folderFront
	var sign []part
	if name == "folder-open" {
		back, front = folderBehind, folderOpen // the front is folded down
	} else if len(lines) > 2 {
		sign = lines[2:] // after the two parts of the plain folder
	}
	var mark paint
	switch t.style {
	case "ada":
		out = append(out, area(back, paint{color("3FA8DC"), color("1668A8"), 24, 8, 24, 40}),
			area(front, paint{color("7FD8F8"), color("2A8BD0"), 20, 17, 28, 41}))
		if name != "folder-open" {
			out = append(out, layer{folderLight, unit, 1, 0, 0, plain(faded(white, .6))})
		}
		mark = plain(white)
	case "pano":
		out = append(out, area(back, plain(color("CE8E14"))), area(front, plain(color("F6BC42"))))
		mark = plain(color("7A4E00"))
	default:
		c := t.tan()
		out = append(out, area(back, plain(c.back)), area(front, plain(c.front)))
		if name == "folder-open" {
			break
		}
		// The accent lies along the edge of the front, like light on a horizon.
		out = append(out, layer{"M9 17.500H39", max(1.8, 1.6*unit), 1, 0, 0, plain(c.tab)})
		mark = plain(c.mark)
	}
	if len(sign) == 0 {
		return out
	}
	const scale = 2.3 // the sign has its middle at 12, 13.600 on the grid of 24
	pen := map[int]float64{16: 1.2, 22: 1.35, 32: 1.6, 64: 2.4}[px]
	return append(out, put(sign, 24*scale, 24, 29.8-(13.6-12)*scale, pen, px, mark, mark)...)
}

// coloured writes the layers as an SVG file.
func coloured(layers []layer, px int) []byte {
	var defs, body strings.Builder
	n := ring.Num
	opacity := func(key string, c brand.Color) string {
		if c.A == 255 {
			return ""
		}
		return fmt.Sprintf(` %s="%s"`, key, n(c.Alpha()))
	}
	for i, l := range layers {
		fill, alpha := l.paint.from.Hex(), opacity("opacity", l.paint.from)
		if p := l.paint; !p.even() {
			fmt.Fprintf(&defs, `<linearGradient id="g%d" gradientUnits="userSpaceOnUse" x1="%s" y1="%s" x2="%s" y2="%s"><stop offset="0" stop-color="%s"%s/><stop offset="1" stop-color="%s"%s/></linearGradient>`,
				i, n(p.x1), n(p.y1), n(p.x2), n(p.y2), p.from.Hex(), opacity("stop-opacity", p.from), p.to.Hex(), opacity("stop-opacity", p.to))
			fill, alpha = fmt.Sprintf("url(#g%d)", i), ""
		}
		body.WriteString("<path")
		if l.scale != 1 || l.x != 0 || l.y != 0 {
			fmt.Fprintf(&body, ` transform="matrix(%s 0 0 %[1]s %s %s)"`, n(l.scale), n(l.x), n(l.y))
		}
		if l.pen > 0 {
			fmt.Fprintf(&body, ` fill="none" stroke="%s" stroke-width="%s"%s d="%s"/>`, fill, n(l.pen), alpha, l.d)
		} else {
			fmt.Fprintf(&body, ` fill="%s"%s d="%s"/>`, fill, alpha, l.d)
		}
	}
	head := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%[1]d" viewBox="0 0 48 48">`, px)
	if defs.Len() > 0 {
		head += "<defs>" + defs.String() + "</defs>"
	}
	return []byte(head + `<g stroke-linecap="round" stroke-linejoin="round">` + body.String() + "</g></svg>\n")
}

// outlines gives the layers as areas for the contact sheets; at turns a pixel of the sheet into its
// colour.
func outlines(layers []layer, px int, put func(p draw.Path, at func(x, y float64) brand.Color)) {
	f := float64(px) / 48
	for _, l := range layers {
		p := draw.MustParse(l.d)
		if l.pen > 0 {
			p = p.Stroke(l.pen)
		}
		put(p.Transform(l.scale*f, l.x*f, l.y*f), func(x, y float64) brand.Color { return l.paint.at(x/f, y/f) })
	}
}
