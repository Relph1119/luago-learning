package main

import (
	"fmt"
	. "luago/go/ch04/src/luago/api"
	"luago/go/ch04/src/luago/state"
)

func main() {
	ls := state.New()
	ls.PushBoolean(true)
	PrintStack(ls)
	ls.PushInteger(10)
	PrintStack(ls)
	ls.PushNil()
	PrintStack(ls)
	ls.PushString("hello")
	PrintStack(ls)
	ls.PushValue(-4)
	PrintStack(ls)
	ls.Replace(3)
	PrintStack(ls)
	ls.SetTop(6)
	PrintStack(ls)
	ls.Remove(-3)
	PrintStack(ls)
	ls.SetTop(-5)
	PrintStack(ls)
}

func PrintStack(ls LuaState) {
	top := ls.GetTop()
	for i := 1; i <= top; i++ {
		t := ls.Type(i)
		switch t {
		case LUA_TBOOLEAN:
			fmt.Printf("[%t]", ls.ToBoolean(i))
		case LUA_TNUMBER:
			fmt.Printf("[%g]", ls.ToNumber(i))
		case LUA_TSTRING:
			fmt.Printf("[%q]", ls.ToString(i))
		default:
			fmt.Printf("[%s]", ls.TypeName(t))
		}
	}
	fmt.Println()
}
