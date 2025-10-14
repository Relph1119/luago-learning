package state

import "luago/binchunk"
import . "luago/api"

type closure struct {
	// 如果proto不为nil，是Lua闭包，否则是Go闭包
	proto  *binchunk.Prototype
	goFunc GoFunction
}

func newLuaClosure(proto *binchunk.Prototype) *closure {
	return &closure{proto: proto}
}

func newGoClosure(f GoFunction) *closure {
	return &closure{goFunc: f}
}
