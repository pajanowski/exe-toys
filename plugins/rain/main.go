package main

import (
	"exe-toys/shared"
	"math/rand/v2"

	"github.com/thebanri/limoni"
	"github.com/thebanri/limoni/widgets"
)

type Drop struct {
	pos shared.Vec3[float32]
	speed float32
}

func NewDrop() Drop {
	return Drop{
		pos: shared.Vec3[float32]{X: float32(rand.Int32N(10)), Y: 0, Z: rand.Float32()},
		speed: rand.Float32(),
	}
}


// return true if persists
// false if shouldn't be updated anymore
func (d *Drop) update() bool {
	d.pos.Y += d.speed
	return true
}

type Rain struct {
	droplets []Drop

	canvas *widgets.Canvas
	width, height uint16
	
}

func Init() shared.Toy {
	w, h := uint16(100), uint16(100)
	return &Rain{
		droplets: make([]Drop, 0),

		canvas: widgets.NewCanvas(w, h),
		width: w,
		height: h,

	}
}

func (r Rain) GetName() string {
	return "Rain"
}

func (r *Rain) update() bool {
	if len(r.droplets) < 10 {
		r.droplets = append(r.droplets, NewDrop())
	}
	for _, drop := range r.droplets {
		drop.update()
	}
	return true
}

func (r *Rain) Run(f *limoni.Frame, ev *limoni.Event) bool {
	header := limoni.NewBlock().
		WithTitleAlign(limoni.AlignCenter).
		WithBorderStyle(limoni.Fg(limoni.RGB(255, 215, 0)))
	  header.WithTitle(" Rain; P to return to picker; ")
	f.RenderWidget(header, f.Area())

	return true
}

var _ shared.Toy = &Rain{}
var Toy = Rain{}
