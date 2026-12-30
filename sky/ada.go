package sky

import "math"

// ribbon is the upper edge of one ribbon, as the points of three Bézier curves in a picture of
// 1440 by 900, and its two colours by night and by day.
type ribbon struct {
	edge       [7][2]float64
	night, day [2]int
}

var ribbons = []ribbon{
	{[7][2]float64{{-60, 330}, {220, 120}, {430, 420}, {760, 260}, {1090, 100}, {1240, 40}, {1500, 210}}, [2]int{0x0E5563, 0x0A2E3A}, [2]int{0xA9DCE3, 0xDDF1EE}},
	{[7][2]float64{{-60, 470}, {240, 250}, {470, 560}, {800, 380}, {1130, 200}, {1260, 190}, {1500, 330}}, [2]int{0x1C8A8F, 0x0C4552}, [2]int{0x6CC3CC, 0xBDE6E4}},
	{[7][2]float64{{-60, 610}, {200, 420}, {520, 690}, {840, 500}, {1160, 310}, {1300, 330}, {1500, 450}}, [2]int{0xF08A5D, 0x7C2F3C}, [2]int{0xFFB38A, 0xFFD9BD}},
	{[7][2]float64{{-60, 690}, {230, 520}, {540, 760}, {880, 590}, {1220, 420}, {1300, 450}, {1500, 560}}, [2]int{0xFFC48C, 0xD9604C}, [2]int{0xFF8B6B, 0xFFC49E}},
	{[7][2]float64{{-60, 760}, {260, 610}, {580, 830}, {920, 680}, {1260, 530}, {1330, 580}, {1500, 660}}, [2]int{0x2BA6A0, 0x0B3F4D}, [2]int{0x8FD6D3, 0xE4F6F1}},
	{[7][2]float64{{-60, 850}, {260, 720}, {620, 900}, {960, 780}, {1300, 660}, {1340, 700}, {1500, 760}}, [2]int{0x0A2B36, 0x051820}, [2]int{0xF7FBFA, 0xD3ECEE}},
}

// table returns the height of the edge at 0, 1, 2 ... units right of -60.
func (r ribbon) table() []float64 {
	out := make([]float64, 1561)
	at := func(s int, t float64) (x, y float64) {
		u := 1 - t
		w := [4]float64{u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t}
		for i, k := range w {
			x += k * r.edge[3*s+i][0]
			y += k * r.edge[3*s+i][1]
		}
		return x, y
	}
	i := 0
	lx, ly := at(0, 0)
	for s := range 2 {
		for k := 1; k <= 4000; k++ {
			x, y := at(s, float64(k)/4000)
			for ; i < len(out) && float64(i)-60 <= x; i++ {
				out[i] = ly
				if x > lx {
					out[i] = mix(ly, y, (float64(i)-60-lx)/(x-lx))
				}
			}
			lx, ly = x, y
		}
	}
	for ; i < len(out); i++ {
		out[i] = ly
	}
	return out
}

// ada lays the ribbons over one another like cloth: each throws a soft shadow on the one behind it
// and catches the light along its edge.
func ada(w, h float64, day bool) func(x, y float64) light {
	unit := h / 900
	px := 1 / unit
	half := w / 2 / unit
	squeeze := math.Min(1, 770/half) // wide screens draw the waves out, upright ones push them together
	if half < 460 {
		squeeze = 460 / half
	}
	air := ramp([]float64{0, 1}, 0x04161D, 0x0B3440)
	edge, shadow := hex(0xFFE2C2), light{.30, .20, .26} // what a shadow leaves of each colour
	line, dark, sheen, silk := .40, .62, .10, .8
	if day {
		air = ramp([]float64{0, 1}, 0xCFEAF0, 0xFBF3E9)
		edge, shadow = hex(0xFFFFFF), light{.58, .64, .70}
		line, dark, sheen, silk = .90, .52, .26, .30
	}
	type band struct {
		at     []float64
		top    float64
		from   light
		to     light
		mirror bool
	}
	bands := make([]band, len(ribbons))
	for i, r := range ribbons {
		c := r.night
		if day {
			c = r.day
		}
		b := band{at: r.table(), top: 900, from: hex(c[0]), to: hex(c[1]), mirror: i%2 == 0}
		for _, y := range b.at {
			b.top = math.Min(b.top, y)
		}
		bands[i] = b
	}
	// height returns the edge at x and how steep it is there.
	height := func(t []float64, x float64) (y, slope float64) {
		x = math.Min(float64(len(t))-2.001, math.Max(1, x+60))
		i := int(x)
		f := x - float64(i)
		a, b := (t[i+1]-t[i-1])/2, 0.0
		if i+2 < len(t) {
			b = (t[i+2] - t[i]) / 2
		}
		return mix(t[i], t[i+1], f), mix(a, b, f)
	}
	return func(x, y float64) light {
		x, y = 720+(x-w/2)/unit*squeeze, y/unit
		c := air(y / 900)
		c = c.times(1 + .03*(fbm(x/520+2, y/260+5, 3)-.5))
		// A wide, soft light behind the highest wave.
		c = blend(c, bands[0].from, .34*math.Exp(-((x-1130)*(x-1130)/260000+(y-190)*(y-190)/52000)))
		for i, b := range bands {
			at, slope := height(b.at, x)
			lean := math.Sqrt(1 + slope*slope*squeeze*squeeze)
			in := (y - at) / lean // how far inside the ribbon, across it
			if in < -140 {
				break // the ribbons in front begin even lower
			}
			if in < 0 {
				k := dark * (.55*math.Exp(in/13) + .45*math.Exp(in/52)) * step(-140, -70, in)
				for j := range c {
					c[j] *= mix(1, shadow[j], k)
				}
			}
			if in < -px {
				continue
			}
			u, v := (x+60)/1560, (y-b.top)/(900-b.top)
			if b.mirror {
				u = 1 - u
			}
			body := blend(b.from, b.to, math.Min(1, (u+v)/2/.75))
			// Folds: broad light and shade that follow the ribbon, and very fine threads.
			next, deep := 900.0, 0.0
			if i+1 < len(bands) {
				next, _ = height(bands[i+1].at, x)
			}
			if next > at {
				deep = math.Min(1, (y-at)/(next-at))
			}
			fold := fbm(x/330+5.3*float64(i), deep*1.1+2.7*float64(i), 3) - .5
			roll := math.Cos(math.Pi * (deep*.9 + .15*math.Sin(x/210+1.9*float64(i))))
			thread := fbm(x/900+float64(i), in/3.1, 2) - .5
			body = body.times(1 + silk*(.30*fold+.07*roll+.035*thread))
			body = blend(body, edge, sheen*(.6*math.Exp(-in/9)+.4*math.Exp(-in/42))*(.55+.9*fbm(x/240+3*float64(i), 1.5, 2)))
			rim := math.Exp(-in*in/(1.1+.5*px*px)) * line * (.45 + 1.1*fbm(x/300+7*float64(i), 6.5, 2))
			body = blend(body, edge, math.Min(1, rim))
			c = blend(c, body, step(-px*.7, px*.7, in))
		}
		return c
	}
}
