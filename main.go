package main

import (
	"exe-toys/dla"

	"github.com/thebanri/limoni"
	// "github.com/thebanri/limoni/widgets"
)

type ExeToysState struct {
	picker Picker
}

func main() {
	dla := dla.NewDLA();
	state := ExeToysState{
		picker: NewPicker(),
	}
	currentScene := "Picker"
	limoni.Run(func(f *limoni.Frame, ev *limoni.Event) bool {
		currentScene = state.picker.GetScene()
		if ev != nil && ev.Type == limoni.EventKey {
			switch ev.Key.Ch {
			case 'd':
				currentScene = "DLA"
			case 'p':
				state.picker.Reset()
			}
		}
		if currentScene == "DLA" {
			exitDla := !dla.Run(f, ev);
			if exitDla {
				state.picker.Reset()
			}
			return true
		} else {
			header := limoni.NewBlock().
				WithTitleAlign(limoni.AlignCenter).
				WithBorderStyle(limoni.Fg(limoni.RGB(255, 215, 0)))
			f.RenderWidget(header, f.Area())
			return state.picker.Picker(f, ev, header.Inner(f.Area()))
		}
	}, limoni.WithFPS(60));
}
