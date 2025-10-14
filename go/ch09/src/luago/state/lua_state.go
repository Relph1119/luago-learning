package state

import . "luago/api"

type luaState struct {
	registry *luaTable // 注册表
	stack    *luaStack
}

/**
 * @Description: 创建luaState实例
 * @return *luaState
 */
func New() *luaState {
	registry := newLuaTable(0, 0)
	// 预先放一个全局环境
	registry.put(LUA_RIDX_GLOBALS, newLuaTable(0, 0))

	ls := &luaState{registry: registry}
	ls.pushLuaStack(newLuaStack(LUA_MINSTACK, ls))
	return ls
}

func (self *luaState) popLuaStack() {
	// 从链表头部删除一个节点即可
	stack := self.stack
	self.stack = stack.prev
	stack.prev = nil
}

func (self *luaState) pushLuaStack(stack *luaStack) {
	stack.prev = self.stack
	self.stack = stack
}
