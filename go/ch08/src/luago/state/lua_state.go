package state

import "luago/binchunk"

type luaState struct {
	stack *luaStack
	proto *binchunk.Prototype // 当前函数原型
	pc    int                 // 程序计数器
}

/**
 * @Description: 创建luaState实例
 * @param stackSize Lua栈初始容量
 * @param proto 函数原型
 * @return *luaState
 */
func New(stackSize int, proto *binchunk.Prototype) *luaState {
	return &luaState{
		stack: newLuaStack(stackSize),
		proto: proto,
		pc:    0,
	}
}
