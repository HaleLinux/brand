package sky

import "math"

// The ring of the desktop Tan: its centre is in the middle of the width and TanY of the height below
// the upper edge, its radius TanR of the height, or TanRNarrow of the width where that is less.
const (
	TanY, TanR, TanRNarrow = 376.0 / 900, 250.0 / 900, .36
)

// TanRing returns the centre and radius of the ring on a picture of w by h pixels.
func TanRing(w, h float64) (x, y, r float64) {
	return w / 2, h * TanY, math.Min(h*TanR, w*TanRNarrow)
}

// tan is the dusk by night and the dawn by day. Lengths are counted from the centre of the ring, whose
// radius is 250; the horizon lies 286 below the centre.
func tan(w, h float64, day bool) func(x, y float64) light {
	const radius, level = 250.0, 286.0
	cx, cy, r := TanRing(w, h)
	unit := r / radius
	px, top, all := 1/unit, cy/unit+level, (h-cy)/unit-level
	narrow := math.Max(1, 600*unit/(w/2)) // on upright screens the coast comes nearer

	air := ramp([]float64{0, .55, 1}, 0x160C1C, 0x3B1830, 0xA8485A)
	water := ramp([]float64{0, 1}, 0x5A2338, 0x120914)
	glow, land, spark := hex(0xFF9E7A), hex(0x0D0610), hex(0xFFC9A8)
	cloud, strength, sparkle, haze := hex(0xE88A78), .46, .50, .50
	if day {
		air = ramp([]float64{0, .55, 1}, 0xFFE9D2, 0xFFC6A0, 0xF58E78)
		water = ramp([]float64{0, 1}, 0xEE8573, 0xA63F58)
		glow, land, spark = hex(0xFFF3DC), hex(0x7E2A48), hex(0xFFE9D2)
		cloud, strength, sparkle, haze = hex(0xFFF0DE), .86, .74, .46
	}
	// sky is what is above the water; up counts from the horizon.
	sky := func(x, up float64, stars_ bool) light {
		y := level - up
		t := 1 - up/top
		c := air(t)
		// Long, thin clouds in the lower half, lit by the ring.
		n := fbm(x/560+3.1, y/42+7.7, 5)
		c = blend(c, cloud, step(.48, .80, n)*step(.38, .80, t)*step(1.02, .93, t)*(.16+.26*math.Exp(-x*x/260000)))
		d := math.Hypot(x, y)
		out := d - radius
		soft := math.Sqrt(out*out+36) - 6
		halo := .62*math.Exp(-out*out/2300) + .38*math.Exp(-soft/22)
		if out > 0 {
			halo = .55*math.Exp(-out*out/3600) + .45*math.Exp(-soft/62)
		}
		veil := .82 + .36*fbm(x/300+9, y/210+4, 4)
		c = blend(c, glow, math.Min(1, strength*halo*veil))
		c = blend(c, glow, .13*math.Exp(-d*d/250000))
		c = blend(c, glow, .30*math.Exp(-up/46)*math.Exp(-x*x/120000)) // where the ring almost touches the sea
		if stars_ && !day {
			s := stars(x*1.35+2000, y*1.35, 1.35*px) * step(.80, .35, t) * (1 - math.Min(1, 1.6*halo))
			c = c.lit(hex(0xF9D9C9), 1.5*s)
		}
		return c
	}
	left := curve([]knot{{290, -3}, {350, 4}, {420, 14}, {490, 25}, {560, 28}, {640, 25}, {730, 31}, {880, 47}, {1020, 38}, {1300, 52}})
	right := curve([]knot{{205, -3}, {300, 5}, {390, 21}, {470, 39}, {560, 48}, {650, 45}, {740, 38}, {860, 52}, {1010, 66}, {1300, 40}})
	far := curve([]knot{{150, -2}, {240, 6}, {330, 17}, {420, 15}, {520, 30}, {620, 24}, {760, 34}, {900, 24}, {1300, 40}})
	// hills are the heights of the near and the far coast above the water.
	hills := func(x float64) (a, b float64) {
		at := math.Abs(x) * narrow
		rough := 2.2*(fbm(x/26, 3.3, 3)-.5) + 5*(fbm(x/110, 8.8, 2)-.5)
		if x < 0 {
			a, b = left(at), .75*far(at+70)
		} else {
			a, b = right(at), far(at)*.95
		}
		return a + rough*step(0, 14, a), b + rough*.4*step(0, 9, b)
	}
	// lamps are the few windows on the shore at night.
	lamps := func(x, up float64) float64 {
		if day {
			return 0
		}
		const cell = 8.5
		i := math.Floor(x / cell)
		sum := 0.0
		for k := i - 1; k <= i+1; k++ {
			mid := (k + hash(int32(k), 41)) * cell
			a, _ := hills(mid)
			if hash(int32(k), 42) < .74 || a < 13 || fbm(mid/60, 5.5, 2) < .46 {
				continue
			}
			at := 2.2 + 5.5*hash(int32(k), 43)
			r := math.Max(.75, .6*px)
			sum += (.35 + .65*hash(int32(k), 44)) * math.Exp(-((x-mid)*(x-mid)+(up-at)*(up-at))/(r*r))
		}
		return sum
	}
	coast := func(c light, x, up float64) light {
		a, b := hills(x)
		c = blend(c, blend(c, land, haze), step(-px, px, b-up))
		// The near land takes a little of the light at its edge.
		body := blend(land, glow, .10*math.Exp(-(a-up)/5)*math.Exp(-x*x/300000))
		if day {
			body = blend(blend(land, air(1), .10), glow, .14*math.Exp(-(a-up)/6)+.06*step(22, 0, up))
		}
		return blend(c, body, step(-px, px, a-up))
	}
	wide := func(near float64) float64 { return mix(250, 120, math.Sqrt(near)) }
	big := [][2]float64{{12, 215}, {30, 150}, {50, 180}, {74, 110}, {100, 135}, {122, 75}, {158, 52}, {190, 34}}
	return func(x, y float64) light {
		x, y = (x-cx)/unit, (y-cy)/unit
		if up := level - y; up > 0 {
			return coast(sky(x, up, true), x, up).lit(hex(0xFFD0A0), lamps(x, up))
		}
		deep := y - level
		near := deep / all
		c := water(near)
		size := 1.5 + 9*near
		wave := fbm(x/(size*17)+40, 24*math.Log(1+deep/15), 3) - .5
		small := fbm(x/(size*6)+11, 58*math.Log(1+deep/15), 2) - .5
		// The sky lies on the water, drawn out by the waves.
		tilt := (90*wave + 50*small) * (.08 + .9*near)
		mirror := coast(sky(x+tilt, deep*1.05+math.Abs(tilt)*.5, false), x+.5*tilt, deep*1.4+(26*wave+44*small)*step(0, 12, deep))
		c = blend(c, mirror, .40*math.Exp(-2.6*near))
		c = c.times(1 + (.15*wave+.15*small)*step(0, 40, deep))
		c = blend(c, spark, .13*math.Exp(-x*x/(wide(near)*wide(near)*.8))*math.Exp(-1.7*near))
		k := .75 * glints(x, deep, all, px, 5, wide)
		for i, g := range big {
			at := g[0] * all / 238 // the height of the sea in the design
			bend := .5 * math.Sin(x/23+float64(i)*2)
			k = math.Max(k, glint(x-14*math.Sin(float64(i)*2.4), deep-at+bend, g[1], 1.6+.6*near, px)*(1-.3*near))
		}
		c = blend(c, spark, sparkle*k)
		if !day { // lamps leave a short streak
			c = c.lit(hex(0xFFD0A0), .35*lamps(x+2*wave, 3.5)*math.Exp(-deep/7))
		}
		return blend(c, blend(c, spark, .35*math.Exp(-x*x/90000)), math.Exp(-deep/(1+px)))
	}
}
