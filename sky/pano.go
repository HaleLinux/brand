package sky

import "math"

// chain is a row of mountains: the corners of its outline in a picture of 1440 by 900, tops and
// valleys in turn, continued on both sides for wide screens.
type chain struct {
	at      [][2]float64
	seed    float64
	rough   float64
	peaks   [][2]float64
	valleys []float64
	light   light
}

func newChain(seed, rough float64, at ...[2]float64) *chain {
	c := &chain{at: at, seed: seed, rough: rough}
	for i := 1; i < len(at)-1; i++ {
		if at[i][1] < at[i-1][1] && at[i][1] < at[i+1][1] {
			c.peaks = append(c.peaks, at[i])
		} else if at[i][1] > at[i-1][1] && at[i][1] > at[i+1][1] {
			c.valleys = append(c.valleys, at[i][0])
		}
	}
	return c
}

// top is the height of the outline at x.
func (c *chain) top(x float64) float64 {
	y := c.at[len(c.at)-1][1]
	for i := 1; i < len(c.at); i++ {
		if a, b := c.at[i-1], c.at[i]; x <= b[0] {
			y = mix(a[1], b[1], math.Max(0, (x-a[0])/(b[0]-a[0])))
			break
		}
	}
	return y + c.rough*(pointed(x/29, c.seed)-.5) + .4*c.rough*(pointed(x/9.5, c.seed+1)-.5)
}

// facing tells how much the slope at (x, y) looks to the light at sun: -1 away from it, 1 towards it.
func (c *chain) facing(x, y, sun, px float64) float64 {
	i := 0
	for i < len(c.valleys) && x > c.valleys[i] {
		i++
	}
	f := c.slope(i, x, y, sun, px)
	// Two mountains meet in a valley that opens downwards.
	for j, side := range [2]float64{-1, 1} {
		if v := i - 1 + j; v >= 0 && v < len(c.valleys) {
			away := -side * (x - c.valleys[v])
			open := 2*px + .95*math.Max(0, y-c.top(c.valleys[v]))
			f = mix(f, c.slope(i+int(side), x, y, sun, px), .5*step(open, 0, away))
		}
	}
	return f
}

// slope is facing for the mountain i alone.
func (c *chain) slope(i int, x, y, sun, px float64) float64 {
	p := c.peaks[max(0, min(i, len(c.peaks)-1))]
	below := math.Max(0, y-p[1])
	// The ridge runs down from the top in a zigzag.
	ridge := p[0] + (pointed(below/31, c.seed+float64(i)+7)-.5)*math.Min(62, below*1.5) + .12*below*math.Copysign(1, hash(int32(i), 9)-.5)
	side := 2*step(-1.2*px, 1.2*px, x-ridge) - 1
	// Smaller ribs stand across the slope.
	rib := x + side*.62*(y-c.top(x))
	crease := pointed(rib/33, c.seed+3) - .5 + .6*(pointed(rib/12, c.seed+4)-.5)
	return side*math.Tanh((sun-p[0])/130) + .75*crease
}

// fir is a tree: the place of its top, half its width and its height.
type fir struct{ x, y, w, h float64 }

// in returns how much of the point is covered by the tree.
func (f fir) in(x, y, px float64) float64 {
	t := (y - f.y) / (f.h * 1.18)
	if t < 0 || t > 1.03 || math.Abs(x-f.x) > f.w*1.6 {
		return 0
	}
	if t > 1 {
		return step(.09*f.w+px, .09*f.w, math.Abs(x-f.x))
	}
	const tiers = 8
	side := 0.0
	if x > f.x {
		side = .37
	}
	k := math.Pow(t, .82)*tiers + side
	n, in := math.Floor(k), k-math.Floor(k)
	reach := .86 + .28*hash(int32(n)+int32(f.x), int32(side*10)+int32(f.y))
	half := f.w * 1.3 * t * (.52 + .48*in) * reach
	return step(half+.6*px, half-.6*px, math.Abs(x-f.x))
}

var (
	farChain = newChain(3, 9, [2]float64{-560, 420}, [2]float64{-390, 330}, [2]float64{-170, 455}, [2]float64{0, 470}, [2]float64{150, 380}, [2]float64{260, 430}, [2]float64{420, 300}, [2]float64{560, 410},
		[2]float64{700, 330}, [2]float64{860, 440}, [2]float64{1010, 350}, [2]float64{1160, 430}, [2]float64{1300, 340}, [2]float64{1440, 420}, [2]float64{1570, 350}, [2]float64{1720, 430}, [2]float64{1860, 340}, [2]float64{2010, 440})
	midChain = newChain(23, 8, [2]float64{-560, 540}, [2]float64{-360, 440}, [2]float64{-170, 530}, [2]float64{0, 540}, [2]float64{120, 470}, [2]float64{300, 520}, [2]float64{460, 400}, [2]float64{620, 510},
		[2]float64{800, 440}, [2]float64{980, 530}, [2]float64{1130, 450}, [2]float64{1290, 520}, [2]float64{1440, 460}, [2]float64{1600, 530}, [2]float64{1770, 440}, [2]float64{2010, 540})
	nearChain = newChain(43, 7, [2]float64{-560, 590}, [2]float64{-380, 540}, [2]float64{-160, 596}, [2]float64{0, 590}, [2]float64{200, 520}, [2]float64{380, 580}, [2]float64{560, 500}, [2]float64{760, 588},
		[2]float64{960, 540}, [2]float64{1180, 596}, [2]float64{1440, 530}, [2]float64{1640, 594}, [2]float64{1830, 525}, [2]float64{2010, 590})
)

// pano is a lake between mountains under a moon or a sun with its halo.
func pano(w, h float64, day bool) func(x, y float64) light {
	const level, sunX, sunY = 618.0, 980.0, 214.0
	// The design is 1440 by 900. Its middle stays in the middle; the shores keep to the edges.
	unit, tall := h/900, 0.0 // pixels per unit
	if h > w {
		unit = w / 900
		tall = h/unit - 900 // the additional height of an upright picture
	}
	px, half, above := .6/unit, w/2/unit, tall*level/900
	sun := 720 + (sunX-720)*math.Min(1, half/600)

	air := ramp([]float64{0, .6, 1}, 0x0A1A37, 0x28547F, 0x86B0C8)
	water := ramp([]float64{0, 1}, 0x54829F, 0x0B1D3A)
	disc, halo := hex(0xF4F7F2), hex(0xCFE6EE)
	chains := []chain{*farChain, *midChain, *nearChain}
	colors := []int{0x5F8CAB, 0x376587, 0x1F4668}
	spit, bank, tree := hex(0x10294A), hex(0x08172E), hex(0x06111F)
	mist, shade, bright, ring := hex(0x7FA9C2), .24, .17, .55
	if day {
		air = ramp([]float64{0, .6, 1}, 0x5FB0E8, 0xA9DAF2, 0xF6F3DF)
		water = ramp([]float64{0, 1}, 0xCBE6EC, 0x4E9BB8)
		disc, halo = hex(0xFFF6D2), hex(0xFFFFFF)
		colors = []int{0xB7D5E4, 0x86B4CF, 0x4F8DB0}
		spit, bank, tree = hex(0x2C6C86), hex(0x1F5560), hex(0x17464C)
		mist, shade, bright, ring = hex(0xEAF1EA), .13, .34, .90
	}
	for i := range chains {
		chains[i].light = hex(colors[i])
	}
	heaven := func(x, y float64) light {
		t := (y + above) / (level + above)
		c := air(t)
		d := math.Hypot(x-sun, y-sunY)
		n := fbm(x/380+1.7, y/30+3.1, 5)
		c = blend(c, halo, step(.52, .82, n)*step(.12, .45, t)*step(.98, .72, t)*map[bool]float64{true: .42, false: .10}[day])
		if !day {
			s := stars(x*1.3+900, (y+above)*1.3, 1.3*px) * step(.72, .3, t) * step(120, 240, d)
			c = c.lit(hex(0xDCEBFA), 1.5*s)
		}
		// The halo: a soft disc of light, darker inside than outside, and the thin ring.
		out := d - 112
		k := .085*math.Exp(-d*d/60000) + .13*math.Exp(-math.Max(0, out)/30)*step(-3, 3, out) + .05*step(3, -3, out)
		if day {
			k = .30*math.Exp(-d*d/70000) + .28*math.Exp(-math.Max(0, out)/34)*step(-3, 3, out) + .17*step(3, -3, out)
		}
		c = blend(c, halo, k)
		c = blend(c, halo, ring*step(1.5+.6*px, 1.5-.6*px, math.Abs(out)))
		c = blend(c, disc, .42*math.Exp(-math.Max(0, d-52)/13))
		face := disc
		if !day { // the seas of the moon
			face = disc.times(1 - .09*step(.42, .68, fbm(((x-sun)*.8+(y-sunY)*.6)/29+4.4, ((y-sunY)*.8-(x-sun)*.6)/29+2.2, 5)))
		}
		return blend(c, face, step(52+.6*px, 52-.6*px, d))
	}
	land := func(c light, x, y float64) light {
		for i := range chains {
			m := &chains[i]
			top := m.top(x)
			if y < top-px {
				continue
			}
			f := m.facing(x, y, sun, px)
			body := m.light
			if f > 0 {
				body = blend(body, blend(halo, disc, .5), bright*f*(1-.18*float64(i)))
			} else {
				body = blend(body, tree, -shade*f)
			}
			foot := math.Min(1, (y-top)/math.Max(30, level-top))
			body = blend(body, mist, step(.15, 1.15, foot)*(.62-.12*float64(i)))
			c = blend(c, body, step(-.8*px, .8*px, y-top))
		}
		return c
	}
	upper := curve([]knot{{330, 0}, {356, 1}, {374, 5}, {382, 11}})
	lower := curve([]knot{{0, 84}, {90, 79}, {180, 70}, {250, 52}, {320, 34}, {362, 23}, {378, 16}, {382, 12}})
	// woods stand on the two tongues of land.
	woods := func(at, y float64) bool {
		if at > 336 || at < -40 {
			return false
		}
		const cell = 7.0
		for k := math.Floor(at/cell) - 1; k <= math.Floor(at/cell)+1; k++ {
			s := int32(k)
			mid, high := (k+.5+.5*(hash(s, 71)-.5))*cell, (7+15*hash(s, 72))*step(338, 270, at)*(.55+.9*fbm(at/60, 2.2, 2))
			t := (y - (level - high)) / (high + 1)
			if t >= 0 && math.Abs(at-mid) < t*cell*.62 {
				return true
			}
		}
		return false
	}
	left := curve([]knot{{0, 764}, {90, 756}, {190, 757}, {290, 778}, {390, 816}, {480, 855}, {560, 903}})
	right := curve([]knot{{0, 780}, {90, 772}, {180, 782}, {270, 810}, {350, 850}, {420, 903}})
	firs := [2][]fir{
		{{30, 640, 22, 120}, {84, 672, 18, 100}, {134, 700, 14, 80}, {-12, 676, 17, 96}, {176, 722, 11, 62}, {58, 706, 12, 62}},
		{{40, 610, 26, 150}, {100, 650, 20, 124}, {156, 690, 16, 96}, {208, 712, 13, 80}, {-8, 668, 18, 104}, {252, 742, 10, 60}, {72, 700, 12, 74}},
	}
	narrow := math.Max(1, 600/half)
	point := func(x, y float64) light {
		x, y = 720+(x-w/2)/unit, y/unit-above
		edge := [2]float64{x - 720 + half, 720 + half - x} // from the left and from the right edge
		var c light
		deep := y - level
		if deep < 0 {
			c = land(heaven(x, y), x, y)
		} else {
			all := (900 - level) * (900 + tall) / 900
			near := deep / all
			c = water(near)
			size := 1.4 + 9*near
			wave := fbm(x/(size*20)+20, 26*math.Log(1+deep/16), 3) - .5
			small := fbm(x/(size*7)+31, 60*math.Log(1+deep/16), 2) - .5
			tilt := (34*wave + 20*small) * (.15 + near)
			mx, my := x+tilt, level-deep*1.18-math.Abs(tilt)*.6
			mirror := land(heaven(mx, my), mx, my)
			c = blend(c, mirror, .46*math.Exp(-1.5*near))
			c = c.times(1 + .11*wave + .10*small)
			wide := func(near float64) float64 { return mix(120, 150, near) }
			k := .62 * glints(x-sun, deep, all, px, 77, wide)
			for i, g := range [][3]float64{{16, 0, 58}, {44, 0, 90}, {74, 1, 42}, {109, -2, 110}, {149, 2, 54}, {196, -6, 72}} {
				k = math.Max(k, glint(x-sun-g[1], deep-g[0]*all/282+.5*math.Sin(x/19+float64(i)), g[2], 2.4+near, px))
			}
			c = blend(c, disc, .18*math.Exp(-(x-sun)*(x-sun)/16000)*math.Exp(-1.2*near))
			c = blend(c, disc, .58*k)
			c = blend(c, mist, .55*math.Exp(-deep/(1.5+px))) // the far shore
		}
		for _, at := range edge {
			at *= narrow
			switch lo := lower(at); {
			case deep < 0 && woods(at, y):
				c = blend(spit, mist, .10)
			case at < 382 && deep >= upper(at) && deep < lo:
				c = blend(spit, bank, .5*deep/84)
				if day {
					c = blend(c, mist, .12*math.Exp(-(lo-deep)/3))
				}
			case at < 392 && deep >= lo: // the land darkens the water before it
				c = blend(c, spit, .42*math.Exp(-(deep-lo)/11)*step(392, 340, at))
			}
		}
		low := y - tall*(900-level)/900 // counted from the lower edge
		for i, at := range edge {
			at *= math.Sqrt(narrow)
			ground := []func(float64) float64{left, right}[i](at) - 2.5*math.Abs(pointed(at/3.1, 5)-.5) - 3*fbm(at/40, 4.4, 2)
			for k := len(firs[i]) - 1; k >= 0; k-- {
				f := firs[i][k]
				leaf := tree
				if k >= 3 {
					leaf = blend(tree, spit, .55) // these stand further back
				}
				c = blend(c, leaf, f.in(at, low, px))
			}
			body := blend(bank, tree, step(0, 110, low-ground)*.8)
			body = body.times(1 + .10*(fbm(at/22, low/7, 3)-.5))
			c = blend(c, body, step(-px, px, low-ground))
		}
		return c
	}
	// Rock, trees and shores have hard edges, so every pixel is the average of four points.
	return func(x, y float64) light {
		c := light{}
		for _, d := range [4][2]float64{{-.125, -.375}, {.375, -.125}, {.125, .375}, {-.375, .125}} {
			c = c.plus(point(x+d[0], y+d[1]), .25)
		}
		return c
	}
}
