package state

import (
	. "luago/api"
	"luago/binchunk"
	"luago/compiler"
	"luago/vm"
)

// mode 可以是 "b"（二进制模式）、"t"（文本模式）或 "bt"（默认模式）
func (self *luaState) Load(chunk []byte, chunkName, mode string) int {
	var proto *binchunk.Prototype
	if binchunk.IsBinaryChunk(chunk) {
		// 加载二进制Lua字节码
		proto = binchunk.Undump(chunk)
	} else {
		// 加载编译Lua源代码
		proto = compiler.Compile(string(chunk), chunkName)
	}

	c := newLuaClosure(proto)
	self.stack.push(c)
	if len(proto.Upvalues) > 0 {
		// 设置_ENV
		env := self.registry.get(LUA_RIDX_GLOBALS)
		c.upvals[0] = &upvalue{&env}
	}
	return LUA_OK
}

func (self *luaState) Call(nArgs, nResults int) {
	val := self.stack.get(-(nArgs + 1))

	// 判断是否是函数
	c, ok := val.(*closure)
	if !ok {
		if mf := getMetafield(val, "__call", self); mf != nil {
			if c, ok = mf.(*closure); ok {
				self.stack.push(val)
				self.Insert(-(nArgs + 2))
				nArgs += 1
			}
		}
	}

	if ok {
		// 判断是Lua闭包还是Go闭包
		if c.proto != nil {
			self.callLuaClosure(nArgs, nResults, c)
		} else {
			self.callGoClosure(nArgs, nResults, c)
		}
	} else {
		panic("not function!")
	}
}

func (self *luaState) callGoClosure(nArgs, nResults int, c *closure) {
	// 创建调用帧
	newStack := newLuaStack(nArgs+LUA_MINSTACK, self)
	newStack.closure = c

	// 把参数值从主调帧里弹出
	if nArgs > 0 {
		args := self.stack.popN(nArgs)
		newStack.pushN(args, nArgs)
	}
	self.stack.pop()

	// 推入被调帧
	self.pushLuaStack(newStack)
	r := c.goFunc(self)
	self.popLuaStack()

	// 把返回值推入主调帧
	if nResults != 0 {
		results := newStack.popN(r)
		self.stack.check(len(results))
		self.stack.pushN(results, nResults)
	}
}

func (self *luaState) callLuaClosure(nArgs, nResults int, c *closure) {
	nRegs := int(c.proto.MaxStackSize) // 寄存器数量
	nParams := int(c.proto.NumParams)  // 固定参数数量
	isVararg := c.proto.IsVararg == 1  // 是否是可变参数

	// 创建一个新调用帧
	newStack := newLuaStack(nRegs+LUA_MINSTACK, self)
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

func (self *luaState) PCall(nArgs, nResults, msgh int) (status int) {
	caller := self.stack
	status = LUA_ERRRUN

	// catch error
	defer func() {
		if err := recover(); err != nil {
			if msgh != 0 {
				panic(err)
			}
			// 从调用栈顶依次弹出调用帧，直到到达发起调用的调用帧为止
			for self.stack != caller {
				self.popLuaStack()
			}
			self.stack.push(err)
		}
	}()

	self.Call(nArgs, nResults)
	status = LUA_OK
	return
}
