package dla

import (
	"exe-toys/shared"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/thebanri/limoni"
	"github.com/thebanri/limoni/core/cell"
	"github.com/thebanri/limoni/widgets"
)

type SettledSet map[shared.Vec2]struct{}

func (s SettledSet) add(p shared.Vec2) {
	s[p] = struct{}{}
}

func (s SettledSet) has(p shared.Vec2) bool {
	_, ok := s[p]
	return ok
}

type State int

const (
	NotReady = iota
	Ready 
	Running
)

type DLA struct {
	walker []shared.Vec2
	settled SettledSet
	settledLock sync.RWMutex
	wait time.Duration

	canvas *widgets.Canvas
	width, height uint16
	
	state State
}

func NewDLA() DLA {
	w, h := uint16(100), uint16(100)
	settled := SettledSet{}
	
	walker := make([]shared.Vec2, 0)
	walker = append(walker, shared.Vec2{
		X: rand.IntN(int(w)),
		Y: rand.IntN(int(h)),
	})

	return DLA{
		walker: walker,
		settled: settled,
		wait: time.Nanosecond * 1000,

		canvas: widgets.NewCanvas(w, h),
		width: w,
		height: h,

		// still want to init width and height once we get the frame
		state: Ready,
	}
}

func Init() shared.Toy {
	ret := NewDLA()
	return &ret
}

func (d *DLA) update() {
	outer:
	for {
		time.Sleep(d.wait)
		for i := range d.walker {
			dir := rand.IntN(4)
			switch dir {
			case 0:
				d.walker[i].X += 1
			case 1:
				d.walker[i].X -= 1
			case 2:
				d.walker[i].Y += 1
			case 3:
				d.walker[i].Y -= 1
			}
			if d.walker[i].Y < 0 {
				d.walker[i].Y = 0 
			}
			if d.walker[i].Y > int(d.height) {
				d.walker[i].Y = int(d.height)
			}
			if d.walker[i].X < 0 {
				d.walker[i].X = 0
			}
			if d.walker[i].X > int(d.width) {
				d.walker[i].X = int(d.width)
			}
			adjacent := d.settled.has(shared.Vec2{X: d.walker[i].X + 1, Y: d.walker[i].Y}) ||
						d.settled.has(shared.Vec2{X: d.walker[i].X - 1, Y: d.walker[i].Y}) ||
						d.settled.has(shared.Vec2{X: d.walker[i].X, Y: d.walker[i].Y + 1}) ||
						d.settled.has(shared.Vec2{X: d.walker[i].X, Y: d.walker[i].Y - 1})
			if adjacent {
				d.settledLock.Lock()
				d.settled.add(d.walker[i])
				d.settledLock.Unlock()
				d.walker[i].X = rand.IntN(int(d.width))
				d.walker[i].Y = rand.IntN(int(d.height))
			}
			if len(d.settled) > (int(d.width) * int(d.height) / 4) {
				break outer
			}
		}
	}
}

func (d *DLA) handleInput(ev *limoni.Event) bool {
	if ev != nil && ev.Type == limoni.EventKey {
		switch ev.Key.Ch {
		case 'q', 'Q':
			return false // Exit application
		case '+', '=':
			d.wait += 500
		// 	count++
		case '-', '_':
			d.wait -= 500
		// 	count--
		case 's', 'S':
			d.state = Ready
		}
		if ev.Key.Type == limoni.KeyEsc {
			return false
		}
		if ev.Key.Type == limoni.KeySpace {
			d.state = Ready
		}
	}
	return true
}

func (d *DLA) draw(f *limoni.Frame, area cell.Rect) {
	red := limoni.Fg(limoni.RGB(255, 0, 0))
	// cyan  := limoni.Fg(limoni.RGB(0, 255, 255))
	// for _, walker := range d.walker {
	// 	d.canvas.Set(walker.X, walker.Y, cyan)
	// }
	d.settledLock.RLock()
	for settled := range d.settled {
		d.canvas.Set(settled.X, settled.Y, red)
	}
	d.settledLock.RUnlock()
	f.RenderWidget(d.canvas, area)
	d.canvas.Reset(d.width, d.height)
}

func (d *DLA) updateDimensions(w, h uint16) {
	d.width = w * 2 
	d.height = h * 4 
	d.settled.add(shared.Vec2{
		X: int(d.width / 2),
		Y: int(d.height / 2),
	})
	d.canvas = widgets.NewCanvas(w, h)
}

func (d *DLA) Run(f *limoni.Frame, ev *limoni.Event) bool {
	ret := d.handleInput(ev)
	area := f.Area()
	header := limoni.NewBlock().
		WithTitleAlign(limoni.AlignCenter).
		WithBorderStyle(limoni.Fg(limoni.RGB(255, 215, 0)))
	if d.state == NotReady {
		header = header.WithTitle(" Press space to start ")
	}
	f.RenderWidget(header, area)
	if d.state == Ready {
		d.updateDimensions(area.Width, area.Height)
		d.state = Running
		go d.update()
	}

	if d.state != NotReady {
		d.draw(f, header.Inner(area))
	}
	return ret
}

func (d *DLA) GetName() string {
	return "DLA"
}
