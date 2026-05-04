package object

type Environment struct {
	store map[string]Object
	outer *Environment
}

func NewEnvironment() *Environment {
	return &Environment{store: map[string]Object{}}
}

func NewEnclosedEnvironment(outer *Environment) *Environment {
	return &Environment{store: map[string]Object{}, outer: outer}
}

func (e *Environment) Get(name string) (Object, bool) {
	if v, ok := e.store[name]; ok {
		return v, true
	}
	if e.outer != nil {
		return e.outer.Get(name)
	}
	return nil, false
}

// Define creates a binding in the current scope.
func (e *Environment) Define(name string, val Object) {
	e.store[name] = val
}

// Set assigns to an existing binding, walking outward to find it. Returns
// false if the name is not bound anywhere.
func (e *Environment) Set(name string, val Object) bool {
	if _, ok := e.store[name]; ok {
		e.store[name] = val
		return true
	}
	if e.outer != nil {
		return e.outer.Set(name, val)
	}
	return false
}
