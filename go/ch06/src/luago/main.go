package main

import (
	"fmt"
	"path/filepath"
)
import "os"
import "luago/binchunk"
import . "luago/api"
import "luago/state"
import . "luago/vm"

func main() {
	if len(os.Args) > 1 {
		inputPath := os.Args[1]
		absPath, err := filepath.Abs(inputPath)
		data, err := os.ReadFile(absPath)
		if err != nil {
			panic(err)
		}

		proto := binchunk.Undump(data)
		luaMain(proto)
	}
}

func luaMain(proto *binchunk.Prototype) {
	// 创建一个新的Lua状态机
	nRegs := int(proto.MaxStackSize)
	ls := state.New(nRegs+8, proto)
	// 在栈里预留出寄存器空间
	ls.SetTop(nRegs)
	for {
		pc := ls.PC()
		inst := Instruction(ls.Fetch())
		if inst.Opcode() != OP_RETURN {
			inst.Execute(ls)

			fmt.Printf("[%02d] %s ", pc+1, inst.OpName())
			printStack(ls)
		} else {
			break
		}
	}
}

func printStack(ls LuaState) {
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
