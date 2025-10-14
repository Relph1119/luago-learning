package state

import (
	"fmt"
	"luago/binchunk"
	"luago/vm"
)

// mode 可以是 "b"（二进制模式）、"t"（文本模式）或 "bt"（默认模式）
func (self *luaState) Load(chunk []byte, chunkName, mode string) int {
	// todo 暂时只支持二进制模式
	proto := binchunk.Undump(chunk)
	c := newLuaClosure(proto)
	self.stack.push(c)
	return 0
}

func (self *luaState) Call(nArgs, nResults int) {
	val := self.stack.get(-(nArgs + 1))
	// 判断是否是函数
	if c, ok := val.(*closure); ok {
		fmt.Printf("call %self<%d,%d>\n", c.proto.Source,
			c.proto.LineDefined, c.proto.LastLineDefined)
		self.callLuaClosure(nArgs, nResults, c)
	} else {
		panic("not function!")
	}
}

func (self *luaState) callLuaClosure(nArgs, nResults int, c *closure) {
	nRegs := int(c.proto.MaxStackSize) // 寄存器数量
	nParams := int(c.proto.NumParams)  // 固定参数数量
	isVararg := c.proto.IsVararg == 1  // 是否是可变参数

	// 创建一个新调用帧
	newStack := newLuaStack(nRegs + 20)
	newStack.closure = c

	// 把函数和参数值一次性从栈顶弹出
	funcAndArgs := self.stack.popN(nArgs + 1)
	newStack.pushN(funcAndArgs[1:], nParams)
	newStack.top = nRegs
	if nArgs > nParams && isVararg {
		// 如果传入参数的数量多于固定参数数量，用可变参数记录下来
		newStack.varargs = funcAndArgs[nParams+1:]
	}

	// 将新调用帧推入调用栈顶，成为当前帧
	self.pushLuaStack(newStack)
	self.runLuaClosure()
	self.popLuaStack()

	// 被调函数运行完毕之后，返回值从新调用帧的栈顶弹出
	if nResults != 0 {
		results := newStack.popN(newStack.top - nRegs)
		// 多退少补
		self.stack.check(len(results))
		self.stack.pushN(results, nResults)
	}
}

func (self *luaState) runLuaClosure() {
	for {
		inst := vm.Instruction(self.Fetch())
		inst.Execute(self)
		if inst.Opcode() == vm.OP_RETURN {
			break
		}
	}
}
