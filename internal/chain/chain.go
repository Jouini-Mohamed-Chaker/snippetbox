package chain

import "net/http"

type Contructor func (http.Handler) http.Handler

type Chain struct {
	constructors []Contructor
}

func New(constructors ...Contructor)Chain{
	c := make([]Contructor, len(constructors))
	copy(c, constructors)
	return Chain{constructors: c}
}

func (c Chain) Then(h http.Handler) http.Handler{
	if h == nil {
		h = http.DefaultServeMux
	}

	for i := len(c.constructors) -1; i>=0 ; i--{
		h = c.constructors[i](h)
	}

	return h
}

func (c Chain) ThenFunc(fn http.HandlerFunc) http.Handler{
	if fn == nil {
		return c.Then(nil)
	}
	return c.Then(fn)
}

func (c Chain) Append(constructors ...Contructor) Chain{
	newCons := make([]Contructor, 0, len(c.constructors) + len(constructors))
	newCons = append(newCons, c.constructors...)
	newCons = append(newCons, constructors...)
	return Chain{constructors: newCons}
}

func (c Chain) Extend (other Chain) Chain {
	return c.Append(other.constructors...)
}