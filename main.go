package main

import (
	"exe-toys/dla"

	"github.com/thebanri/limoni"
	// "github.com/thebanri/limoni/widgets"
)

type Scene int

const (
	Picker = iota
	DLA
)


func main() {
	dla := dla.NewDLA();
	currentScene := Picker
	limoni.Run(func(f *limoni.Frame, ev *limoni.Event) bool {
		if ev != nil && ev.Type == limoni.EventKey {
			switch ev.Key.Ch {
			case 'd':
				currentScene = DLA 
			case 'p':
				currentScene = Picker
			}
		}
		if currentScene == DLA {
		  return dla.Run(f, ev);
		} else {
			header := limoni.NewBlock().
				WithTitle(" Press D to start DLA").
				WithTitleAlign(limoni.AlignCenter).
				WithBorderStyle(limoni.Fg(limoni.RGB(255, 215, 0)))
			f.RenderWidget(header, f.Area())
			return true
		}
	}, limoni.WithFPS(60));
}
