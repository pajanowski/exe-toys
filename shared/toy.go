package shared

import "github.com/thebanri/limoni"

type Toy interface {
	GetName() string
	Run(f *limoni.Frame, ev *limoni.Event) bool
}
