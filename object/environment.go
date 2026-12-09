package object

import "github.com/BobdaProgrammer/bolt/ast"

type EnvType string

const (
	FORENV      = "FOR"
	PROGRAMENV  = "PROGRAM"
	FUNCTIONENV = "FUNCTION"
	IFENV       = "IF"
)

func AddDeferToEnv(def *ast.Defer, env *Environment) {
	if env.Type == PROGRAMENV || env.Type == FUNCTIONENV {
		env.Defers = append(env.Defers, def.Exp)
	} else if env.outer != nil {
		AddDeferToEnv(def, env.outer)
	}
}

func NewEnclosedEnvironment(outer *Environment, InFor bool, IsStd bool, et EnvType) *Environment {
	env := NewEnvironment(InFor, IsStd, et)
	env.outer = outer
	return env
}

func NewEnvironment(InFor bool, IsStd bool, et EnvType) *Environment {
	s := make(map[string]*Cell)
	e := &Environment{store: s, outer: nil, Type: et, Exports: make(map[string]Object), Exporting: false, IsStd: IsStd, Defers: []ast.Expression{}}
	if InFor {
		e.InFor = true
	} else {
		e.InFor = false
	}
	return e
}

type Cell struct {
	Value *Object
}

type Environment struct {
	store     map[string]*Cell
	outer     *Environment
	Type      EnvType
	InFor     bool
	Exports   map[string]Object
	Exporting bool
	IsStd     bool
	Defers    []ast.Expression
}

func (e *Environment) Get(name string) (Object, bool) {
	obj, ok := e.store[name]

	if !ok && e.outer != nil {
		return e.outer.Get(name)
	}

	if ok {
		return *obj.Value, ok
	}
	return nil, false
}

func (e *Environment) GetCell(name string) (*Cell, bool) {
	obj, ok := e.store[name]

	if !ok && e.outer != nil {
		return e.outer.GetCell(name)
	}

	if ok {
		return obj, ok
	}
	return nil, false
}

func (e *Environment) AssignSet(name string, val Object) Object {
	if name == "_" {
		return val
	}
	if _, ok := e.store[name]; !ok {
		return e.outer.AssignSet(name, val)
	} else {
		e.store[name] = &Cell{Value: &val}
	}
	return val
}

func (e *Environment) Set(name string, val Object) Object {
	if name == "_" {
		return val
	}
	e.store[name] = &Cell{Value: &val}
	return val
}

func (e *Environment) SetRef(name string, val *Object) *Object {
	if name == "_" {
		return val
	}
	e.store[name] = &Cell{Value: val}
	return val
}

func (e *Environment) SetCell(name string, val *Cell) *Cell {
	if name == "_" {
		return val
	}
	e.store[name] = val
	return val
}
