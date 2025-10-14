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

func (s *luaState) popLuaStack() {
	// 从链表头部删除一个节点即可
	stack := s.stack
	s.stack = stack.prev
	stack.prev = nil
}

func (s *luaState) pushLuaStack(stack *luaStack) {
	stack.prev = s.stack
	s.stack = stack
}
