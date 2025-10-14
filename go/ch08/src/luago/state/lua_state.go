package state

type luaState struct {
	stack *luaStack
}

/**
 * @Description: 创建luaState实例
 * @return *luaState
 */
func New() *luaState {
	return &luaState{
		stack: newLuaStack(20),
	}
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
