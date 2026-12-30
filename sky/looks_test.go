package sky

import (
	"math"
	"testing"
)

var looks = []Look{Eclipse, Sea, Ridges, Trails, Frost, Tan, Ada, Pano}

// The night must stay dark and the day light on wide and upright screens, or words on them get lost.
func TestLooks(t *testing.T) {
	for _, l := range looks {
		mean := map[Mood]float64{}
		for _, m := range []Mood{Night, Day} {
			for _, size := range [][2]int{{480, 270}, {270, 480}} {
				img := Scene{W: size[0], H: size[1], Mood: m, Look: l}.Paint()
				sum := 0.0
				for i := 0; i < len(img.Pix); i += 4 {
					sum += float64(img.Pix[i+1])
				}
				mean[m] = sum / float64(size[0]*size[1])
				if m == Night && mean[m] > 80 || m == Day && mean[m] < 150 {
					t.Errorf("%s, mood %d, %v: the average is %.0f", l, m, size, mean[m])
				}
			}
		}
	}
}

// The desktop lays its ring where TanRing says, so the glow must be strongest there on every screen.
func TestTanGlow(t *testing.T) {
	for _, m := range []Mood{Night, Day} {
		for _, size := range [][2]int{{480, 270}, {480, 300}, {480, 320}, {860, 360}, {270, 480}} {
			s := Scene{W: size[0], H: size[1], Mood: m, Look: Tan}
			color := s.colors()
			x, y, r := TanRing(float64(s.W), float64(s.H))
			ring := func(k float64) (sum float64) {
				for i := range 24 { // the upper half; below lies the bright horizon
					sin, cos := math.Sincos(math.Pi * float64(i) / 23)
					c := color(x+k*r*cos, y-k*r*sin)
					sum += c[1]
				}
				return sum
			}
			if on := ring(1); on <= ring(.82) || on <= ring(1.12) {
				t.Errorf("mood %d, %v: the glow is not on the ring: %.0f inside, %.0f on it, %.0f outside", m, size, ring(.82), on, ring(1.12))
			}
			if y+r > float64(s.H) || y-r < 0 || x+r > float64(s.W) {
				t.Errorf("%v: the ring leaves the picture", size)
			}
		}
	}
}

// Trees, shores and ribbons keep to the picture they were designed as: a few points of 1440x900.
func TestDesktopPictures(t *testing.T) {
	for _, p := range []struct {
		look Look
		mood Mood
		x, y float64
		want [3]float64
	}{
		{Tan, Night, 60, 20, [3]float64{0x16, 0x0C, 0x1C}},
		{Tan, Day, 60, 20, [3]float64{0xFF, 0xE9, 0xD2}},
		{Tan, Night, 1300, 645, [3]float64{0x0D, 0x06, 0x10}},
		{Ada, Night, 40, 480, [3]float64{0x1C, 0x8A, 0x8F}},
		{Ada, Day, 1300, 420, [3]float64{0xFF, 0xB3, 0x8A}},
		{Pano, Night, 980, 214, [3]float64{0xF4, 0xF7, 0xF2}},
		{Pano, Day, 980, 214, [3]float64{0xFF, 0xF6, 0xD2}},
		{Pano, Day, 60, 860, [3]float64{0x1F, 0x55, 0x60}},
	} {
		got := Scene{W: 1440, H: 900, Mood: p.mood, Look: p.look}.colors()(p.x, p.y)
		for i := range got {
			if math.Abs(got[i]-p.want[i]) > 24 {
				t.Errorf("%s, mood %d at %v,%v: %.0f, wanted about %.0f", p.look, p.mood, p.x, p.y, got, p.want)
				break
			}
		}
	}
}
