package main

import "os"
import "luago/state"

func main() {
	if len(os.Args) > 1 {
		inputPath := os.Args[1]
		data, err := os.ReadFile(inputPath)
		if err != nil {
			panic(err)
		}
		ls := state.New()
		ls.Load(data, inputPath, "b")
		ls.Call(0, 0)
	}
}
