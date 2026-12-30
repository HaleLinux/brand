package icons

import (
	"fmt"
	"image"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/HaleLinux/brand"
	"github.com/HaleLinux/brand/draw"
	"github.com/HaleLinux/brand/internal/output"
	"github.com/HaleLinux/brand/internal/sheet"
	"github.com/HaleLinux/brand/typeset"
)

// drawn is a coloured icon and the names that show it.
type drawn struct {
	key    string
	from   int // smaller sizes show the lines
	layers func(px int) []layer
	names  []string
}

// drawnIcons lists the coloured icons of the theme: the tiles, then the folders.
func (t Theme) drawnIcons(all map[string][]part, every map[string]name) (out []drawn, err error) {
	tiles, glyphs, err := readTiles(all)
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{}
	for _, i := range tiles {
		for _, n := range i.names {
			if every[n].drawing == "" {
				return nil, fmt.Errorf("tiles.txt: %s is not in names.txt", n)
			}
			if taken[n] {
				return nil, fmt.Errorf("tiles.txt: %s has two tiles", n)
			}
			taken[n] = true
		}
		out = append(out, drawn{i.glyph, i.from, func(px int) []layer { return t.tile(i, glyphs[i.glyph], px) }, i.names})
	}
	folders := map[string][]string{}
	for _, n := range slices.Sorted(maps.Keys(every)) {
		e := every[n]
		key := e.drawing
		if n == "user-desktop" {
			key = "folder-desktop" // the folder of that name in the home of a person
		}
		if e.context == "Places" && strings.HasPrefix(key, "folder") && !taken[n] {
			folders[key] = append(folders[key], n)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(folders)) {
		out = append(out, drawn{key, 16, func(px int) []layer { return t.folder(key, all[key], px) }, folders[key]})
	}
	return out, nil
}

// twin is the theme whose coloured files this one shares: Ada and Pano look the same day and night.
func (t Theme) twin() string {
	if t.Dark && t.style != "tan" {
		return strings.TrimSuffix(t.Name, "-dark")
	}
	return ""
}

// generateStyled writes a theme with coloured icons. All that is not coloured are links to the lines
// of Hale and Hale-line: whole directories where nothing is coloured, single files elsewhere. The
// names have to be in this theme, see split. Names that end in -symbolic always mean the lines.
func (t Theme) generateStyled(dir string, all map[string][]part, every map[string]name) error {
	root := dir + "/" + t.Name
	if err := os.RemoveAll(root); err != nil { // a directory may have been a link before
		return err
	}
	icons, err := t.drawnIcons(all, every)
	if err != nil {
		return err
	}
	mood := map[bool]string{true: "-dark"}[t.Dark]
	hale, _ := split(every)
	owner := map[string]*drawn{} // the coloured icon of a name
	busy := map[string]bool{}    // contexts with coloured icons
	for i := range icons {
		for _, n := range icons[i].names {
			owner[n] = &icons[i]
			busy[every[n].context] = true
		}
	}
	// line is the link that leads to the lines of a name.
	line := func(n string, px int) string {
		e, from := every[n], "Hale"+mood
		if e.line {
			from = "Hale-line" + mood
		}
		return fmt.Sprintf("../../../%s/%d/%s/%s.svg", from, px, contexts[e.context], e.first)
	}
	d, used := output.New(root), map[string]bool{}
	for _, e := range hale {
		used[e.context] = true
	}
	for _, s := range sizes {
		for c := range used {
			if !busy[c] {
				if err := d.Link(fmt.Sprintf("%d/%s", s.px, contexts[c]), fmt.Sprintf("../../Hale%s/%d/%s", mood, s.px, contexts[c])); err != nil {
					return err
				}
			}
		}
		first := map[string]string{} // context and key to the file
		for _, n := range slices.Sorted(maps.Keys(every)) {
			e, o := every[n], owner[n]
			if !busy[e.context] || e.line && o == nil {
				continue
			}
			sub := fmt.Sprintf("%d/%s/", s.px, contexts[e.context])
			if o != nil && every[n+"-symbolic"].drawing == "" {
				if err := d.Link(sub+n+"-symbolic.svg", line(n, s.px)); err != nil {
					return err
				}
			}
			if o == nil || s.px < o.from {
				err = d.Link(sub+n+".svg", line(n, s.px))
			} else if key := sub + o.key; first[key] != "" {
				err = d.Link(sub+n+".svg", first[key]+".svg")
			} else if first[key] = n; t.twin() != "" {
				err = d.Link(sub+n+".svg", "../../../"+t.twin()+"/"+sub+n+".svg")
			} else {
				err = d.Write(sub+n+".svg", coloured(o.layers(s.px), s.px))
			}
			if err != nil {
				return err
			}
		}
	}
	return t.finish(d, used)
}

// ground is what the icons usually lie on in this desktop, for the sheets.
func (t Theme) ground() (back, text brand.Color) {
	c := map[string][2]string{
		"tan": {"FFFFFF", "34101F"}, "tan-dark": {"251830", "FBEFEA"},
		"ada": {"EAF3F5", "10272E"}, "ada-dark": {"0B1F26", "F2F8F9"},
		"pano": {"F3F7FA", "14202C"}, "pano-dark": {"151E2A", "F1F5FA"},
	}[strings.TrimPrefix(t.Name, "Hale-")]
	return color(c[0]), color(c[1])
}

// styledSheet shows every coloured icon in the sizes one meets; where the small ones are lines, the
// lines.
func (t Theme) styledSheet(all map[string][]part, every map[string]name) (*image.NRGBA, error) {
	icons, err := t.drawnIcons(all, every)
	if err != nil {
		return nil, err
	}
	back, text := t.ground()
	show := []int{96, 64, 48, 32, 22, 16}
	const cols, w, h = 4, 372, 132
	s := sheet.New(cols*w+24, (len(icons)+cols-1)/cols*h+24, back)
	inked := t
	inked.Mood.Text = text
	for i, o := range icons {
		x, y := float64(24+i%cols*w), float64(20+i/cols*h)
		left := x
		for _, px := range show {
			top := y + float64(96-px)/2
			if px < o.from {
				inked.paint(all[every[o.names[0]].drawing], px, func(p draw.Path, c brand.Color) { s.Path(p, 1, left, top, c) })
			} else {
				from := px // the size the drawing is made for
				if px >= 48 {
					from = 64
				}
				outlines(o.layers(from), px, func(p draw.Path, at func(x, y float64) brand.Color) { s.Shade(p, left, top, at) })
			}
			left += float64(px) + 12
		}
		if _, err := s.Text(typeset.Style{Font: typeset.Text(), Size: 11}, x, y+114, o.names[0], text); err != nil {
			return nil, err
		}
	}
	return s.Image(), nil
}
