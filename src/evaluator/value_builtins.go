package evaluator

import "monkey-go/src/object"

// LookupValueBuiltin exposes only context-independent prelude objects to
// other execution backends. Returning the existing object preserves
// identity and error semantics without invoking the interpreter.
func LookupValueBuiltin(name string)(*object.Builtin,bool){
	switch name{
	case "int","float","string","type","range","some","none","ok","err":
		fn,ok:=builtins[name]
		return fn,ok
	default:return nil,false
	}
}
