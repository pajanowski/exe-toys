package main

import (
	"exe-toys/shared"
	"fmt"

	"github.com/thebanri/limoni"
)

type Rain struct {
}

func Init() shared.Toy {
	return &Rain{
	}
}

func (r Rain) GetName() string {
	return "Rain"
}


func (r *Rain) Run(f *limoni.Frame, ev *limoni.Event) bool {
	fmt.Println("Hello world")
	return true
}

var _ shared.Toy = &Rain{}
var Toy = Rain{}
