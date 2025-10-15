package main

import (
	"fmt"
	. "luago/api"
	"os"
)
import "luago/state"

func main() {
	if len(os.Args) > 1 {
		inputPath := os.Args[1]
		data, err := os.ReadFile(inputPath)
		if err != nil {
			panic(err)
		}
		ls := state.New()
		ls.Register("print", print)
		ls.Load(data, inputPath, "b")
		ls.Call(0, 0)
	}
}

func print(ls LuaState) int {
	nArgs := ls.GetTop()
	for i := 1; i <= nArgs; i++ {
		if ls.IsBoolean(i) {
			fmt.Printf("%t", ls.ToBoolean(i))
		} else if ls.IsString(i) {
			fmt.Print(ls.ToString(i))
		} else {
			fmt.Print(ls.TypeName(ls.Type(i)))
		}
		if i < nArgs {
			fmt.Print("\t")
		}
	}
	fmt.Println()
	return 0
}
