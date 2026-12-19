package main

import (
	"fmt"

	"github.com/thebanri/limoni"
	"github.com/thebanri/limoni/core/cell"
	"github.com/thebanri/limoni/widgets"
)

type Picker struct {
	selectedIndex int
	items []string

	highlightedIndex int
	drawItems []string
}

func NewPicker() Picker {
	pickerItems := []string{
		"Picker",
		"DLA",
	}
	return Picker{
		highlightedIndex: 0,
		items: pickerItems,
		drawItems: make([]string, len(pickerItems)),
	}
}

func (p *Picker) handleKeyEvent(ev *limoni.Event) bool {
	if ev != nil && ev.Type == limoni.EventKey {
		switch ev.Key.Ch {
		case 'q', 'Q':
			return false // Exit application
		}
		if ev.Key.Type == limoni.KeyEsc {
			return false
		}
		if ev.Key.Type == limoni.KeyEnter {
			p.selectedIndex = p.highlightedIndex
		}
		if ev.Key.Type == limoni.KeyDown {
			p.highlightedIndex = min(p.highlightedIndex+1, len(p.items))
		}
		if ev.Key.Type == limoni.KeyUp{
			p.highlightedIndex = max(p.highlightedIndex-1, 0)
		}
	}
	return true
}

func (p Picker) GetScene() string {
	return p.items[p.selectedIndex]
}

func (p *Picker) Reset() {
	p.selectedIndex = 0
}

func (p *Picker) Picker(f *limoni.Frame, ev *limoni.Event, inner cell.Rect) bool {
	ret := p.handleKeyEvent(ev)
	for i, v := range p.items {
		if i == p.highlightedIndex {
			p.drawItems[i] = fmt.Sprintf(" * %s", v)
		} else {
			p.drawItems[i] = fmt.Sprintf("   %s", v)
		}
	}
	list := widgets.NewList(p.drawItems...)
	f.RenderWidget(list, inner)
	return ret
}
