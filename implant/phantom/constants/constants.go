package constants

import "reflect"


var (
	PhantomName = `{{.Name}}`
)

type Message struct {
	Command string `c2:"[[GenerateCanary]]"`
}

var _ = reflect.TypeOf(Message{})
