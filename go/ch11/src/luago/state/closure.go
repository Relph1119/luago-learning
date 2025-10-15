package state

import "luago/binchunk"
import . "luago/api"

type upvalue struct {
	val *luaValue
}

type closure struct {
	// 如果proto不为nil，是Lua闭包，否则是Go闭包
	proto  *binchunk.Prototype
	goFunc GoFunction
	upvals []*upvalue // 闭包捕获外围函数的局部变量
}

func newLuaClosure(proto *binchunk.Prototype) *closure {
	c := &closure{proto: proto}
	if nUpvals := len(proto.Upvalues); nUpvals > 0 {
		c.upvals = make([]*upvalue, nUpvals)
	}
	return c
}

func newGoClosure(f GoFunction, nUpvals int) *closure {
	c := &closure{goFunc: f}
	if nUpvals > 0 {
		c.upvals = make([]*upvalue, nUpvals)
	}
	return c
}
