package main

import (
	"io/fs"
	"os"
	"plugin"


	"exe-toys/dla"
	"exe-toys/shared"

	"github.com/thebanri/limoni"
	// "github.com/thebanri/limoni/widgets"
)

type ExeToysState struct {
	picker Picker
	plugins map[string]shared.Toy
}

func (e *ExeToysState) loadPlugins() {
	matches, _ := fs.Glob(os.DirFS("./build"), "*.so")
	for _, match := range matches {
		pluginMatch := "./build/" + match
		plugin, err := plugin.Open(pluginMatch)
		if err != nil {
			panic(err)
		}
		toyInit, err := plugin.Lookup("Init")
		if err != nil {
			panic(err)
		}

		toyInitFunc := toyInit.(func() shared.Toy)
		var toy shared.Toy = toyInitFunc()
		e.picker.items = append(e.picker.items, toy.GetName())
		e.picker.drawItems = append(e.picker.drawItems, toy.GetName())
		e.plugins[toy.GetName()] = toy
	}
  }

func main() {
	dla := dla.NewDLA();
	state := ExeToysState{
		picker: NewPicker(),
		plugins: make(map[string]shared.Toy),
	}
	state.loadPlugins()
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
			toy, ok := state.plugins[currentScene]
			if ok {
			  return toy.Run(f, ev)
			}
			header := limoni.NewBlock().
				WithTitleAlign(limoni.AlignCenter).
				WithBorderStyle(limoni.Fg(limoni.RGB(255, 215, 0)))
			f.RenderWidget(header, f.Area())
			return state.picker.Picker(f, ev, header.Inner(f.Area()))
		}
	}, limoni.WithFPS(60));
}
