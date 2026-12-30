package icons

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/HaleLinux/brand/draw"
)

// styled returns the themes with coloured icons.
func styled() (out []Theme) {
	for _, t := range Themes() {
		if t.style != "" {
			out = append(out, t)
		}
	}
	return out
}

func TestGlyphs(t *testing.T) {
	all, _ := load(t)
	tiles, glyphs, err := readTiles(all)
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, i := range tiles {
		used[i.glyph] = true
	}
	for n, parts := range glyphs {
		if !used[n] {
			t.Errorf("no tile shows %s", n)
		}
		for _, p := range parts {
			lo, hi, ok := draw.MustParse(p.d).Bounds()
			edge := 0.0
			if !roles[p.kind].filled {
				edge = .9
			}
			if !ok || lo.X-edge < 0 || lo.Y-edge < 0 || hi.X+edge > 24 || hi.Y+edge > 24 {
				t.Errorf("%s reaches from %.2f,%.2f to %.2f,%.2f", n, lo.X-edge, lo.Y-edge, hi.X+edge, hi.Y+edge)
			}
		}
	}
}

// The coloured themes draw the programs of the system and leave all others alone: no name of theirs,
// and no shorter one, may answer for a program that is not in tiles.txt.
func TestTilesAreForTheSystemOnly(t *testing.T) {
	all, every := load(t)
	hale, _ := split(every)
	for _, theme := range styled() {
		icons, err := theme.drawnIcons(all, every)
		if err != nil {
			t.Fatal(err)
		}
		held := map[string]name{}
		for n, e := range hale {
			held[n] = e
		}
		for _, o := range icons {
			for _, n := range o.names {
				held[n] = every[n]
			}
		}
		for n := range every {
			if _, ours := held[n]; !ours && found(held, n) != "" {
				t.Errorf("%s: %s would show %s", theme.Name, n, found(held, n))
			}
		}
		for _, n := range []string{"firefox", "org.mozilla.firefox", "kate", "org.kde.kate", "org.kde.konsole", "org.kde.elisa", "vlc", "org.gnome.Nautilus"} {
			if f := found(held, n); f != "" {
				t.Errorf("%s: %s would show %s", theme.Name, n, f)
			}
		}
		for _, n := range readLines(t, "testdata/system-programs.txt") {
			if !slices.ContainsFunc(icons, func(o drawn) bool { return slices.Contains(o.names, n) }) {
				t.Errorf("%s: the system program with the icon %s has no tile", theme.Name, n)
			}
		}
	}
}

// Names that end in -symbolic, and the small sizes of the tiles, show the lines that KDE can paint.
func TestSmallAndSymbolicAreLines(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(dir); err != nil {
		t.Fatal(err)
	}
	for _, theme := range styled() {
		for path, line := range map[string]bool{
			"16/apps/org.kde.dolphin.svg": true, "22/apps/org.kde.dolphin.svg": false, "64/apps/org.kde.dolphin.svg": false,
			"22/apps/org.kde.dolphin-symbolic.svg": true, "64/apps/memo-symbolic.svg": true, "64/apps/memo.svg": false,
			"22/places/user-trash.svg": true, "32/places/user-trash.svg": false, "22/places/folder-music-symbolic.svg": true,
			"16/places/folder.svg": false, "64/places/hale-start.svg": true, "22/actions/edit-copy.svg": true,
			"22/devices/printer.svg": true, "64/devices/printer.svg": false, "64/devices/drive-harddisk.svg": true,
		} {
			b, err := os.ReadFile(filepath.Join(dir, theme.Name, path))
			if err != nil {
				t.Error(err)
				continue
			}
			if got := strings.Contains(string(b), "current-color-scheme"); got != line {
				t.Errorf("%s/%s: lines %v, wanted %v", theme.Name, path, got, line)
			}
			if err := xml.Unmarshal(b, new(struct{ XMLName xml.Name })); err != nil {
				t.Errorf("%s/%s: %v", theme.Name, path, err)
			}
		}
	}
}

func TestMistakesInTheTiles(t *testing.T) {
	for _, l := range []string{
		"x", "x | 112233 445566 | 112233 | quiet |", "x | 112233 | 112233 | quiet | a", "x | 112233 445566 | red | quiet | a",
		"x | 112233 445566 | 112233 | soft | a", "x | 112233 44556 | 112233 | loud | a",
	} {
		if _, err := readTile(l); err == nil {
			t.Errorf("%q was accepted", l)
		}
	}
}
