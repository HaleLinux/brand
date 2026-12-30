package sky

import "math"

// The pictures of the three desktops. Unlike the other looks they are painted with the colours a
// person sees (sRGB, 0 to 1), because the designs of the desktops name them that way.
const (
	Tan  Look = "tan"  // dusk and dawn over the sea; the desktop lays its ring into the glow
	Ada  Look = "ada"  // flowing ribbons
	Pano Look = "pano" // a lake between mountains
)

// desktops makes the painter of a picture of w by h pixels.
var desktops = map[Look]func(w, h float64, day bool) func(x, y float64) light{Tan: tan, Ada: ada, Pano: pano}

// hex is a colour written as in the designs, 0xRRGGBB.
func hex(c int) light {
	return light{float64(c>>16) / 255, float64(c>>8&255) / 255, float64(c&255) / 255}
}

// lit adds light the way a screen does: it never gets brighter than white.
func (l light) lit(c light, k float64) light {
	for i := range l {
		l[i] = 1 - (1-l[i])*(1-math.Min(1, c[i]*k))
	}
	return l
}

// times makes a colour darker or lighter.
func (l light) times(k float64) light {
	for i := range l {
		l[i] = math.Min(1, l[i]*k)
	}
	return l
}

// knot is a value at a place, for curves through given points.
type knot struct{ at, v float64 }

// curve goes smoothly through the points and never beyond their values. Outside it stays level.
func curve(k []knot) func(float64) float64 {
	n := len(k)
	slope := make([]float64, n)
	for i := 1; i < n-1; i++ {
		a := (k[i].v - k[i-1].v) / (k[i].at - k[i-1].at)
		b := (k[i+1].v - k[i].v) / (k[i+1].at - k[i].at)
		if a*b > 0 {
			slope[i] = 2 * a * b / (a + b)
		}
	}
	return func(x float64) float64 {
		if x <= k[0].at {
			return k[0].v
		}
		for i := 1; i < n; i++ {
			if x > k[i].at {
				continue
			}
			w := k[i].at - k[i-1].at
			t := (x - k[i-1].at) / w
			u := t * t * (3 - 2*t)
			return k[i-1].v*(1-u) + k[i].v*u + w*t*(1-t)*((1-t)*slope[i-1]-t*slope[i])
		}
		return k[n-1].v
	}
}

// ramp is a gradient without the edges one sees where straight ones meet.
func ramp(at []float64, colors ...int) func(float64) light {
	var c [3]func(float64) float64
	for i := range c {
		k := make([]knot, len(at))
		for j := range at {
			k[j] = knot{at[j], hex(colors[j])[i]}
		}
		c[i] = straight(k)
	}
	return func(t float64) light { return light{c[0](t), c[1](t), c[2](t)} }
}

// straight goes through the points in straight lines with the corners rounded off.
func straight(k []knot) func(float64) float64 {
	line := func(x float64) float64 {
		if x <= k[0].at {
			return k[0].v
		}
		for i := 1; i < len(k); i++ {
			if x <= k[i].at {
				return mix(k[i-1].v, k[i].v, (x-k[i-1].at)/(k[i].at-k[i-1].at))
			}
		}
		return k[len(k)-1].v
	}
	return func(x float64) float64 {
		sum := 0.0
		for i := -4; i <= 4; i++ {
			sum += line(x + float64(i)*.035)
		}
		return sum / 9
	}
}

// pointed is noise in straight pieces, for edges of rock.
func pointed(x, seed float64) float64 {
	i := math.Floor(x)
	return mix(hash(int32(i), int32(seed)), hash(int32(i)+1, int32(seed)), x-i)
}

// glint is a flat, pointed sliver of light: 1 inside, 0 outside.
func glint(dx, dy, long, thick, px float64) float64 {
	t := dx / long
	if t <= -1 || t >= 1 {
		return 0
	}
	half := thick * (1 - t*t)
	return math.Min(1, half/(.5*px)) * step(half+.6*px, half-.6*px, math.Abs(dy))
}

// glints are the many small slivers around the big ones, in rows that lie closer in the distance.
// width tells how far the light reaches sideways at a depth from 0 to 1.
func glints(x, deep, all, px float64, seed int32, width func(float64) float64) float64 {
	const grow = 1.17
	row := math.Floor(math.Log(1+deep*(grow-1)/4.2) / math.Log(grow))
	best := 0.0
	for r := row - 1; r <= row+1; r++ {
		if r < 0 {
			continue
		}
		at := 4.2 * (math.Pow(grow, r+.5) - 1) / (grow - 1)
		near := math.Min(1, at/all)
		cell := 52 + 170*near
		col := math.Floor(x / cell)
		for c := col - 1; c <= col+1; c++ {
			i, j := int32(c)+seed, int32(r)*7+seed
			mid := (c + hash(i, j)) * cell
			w := width(near)
			strength := math.Exp(-mid*mid/(w*w)) * (.35 + .65*hash(i, j+1))
			if hash(i, j+2) > .25+.75*strength {
				continue
			}
			g := glint(x-mid, deep-at-(hash(i, j+3)-.5)*at*.12, cell*(.22+.42*hash(i, j+4)), .55+1.5*near, px)
			best = math.Max(best, g*strength*(1-.35*near))
		}
	}
	return best
}
