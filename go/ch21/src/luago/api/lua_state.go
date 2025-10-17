package api

type LuaType = int
type ArithOp = int
type CompareOp = int

type BasicAPI interface {
	// 基础栈操作
	GetTop() int
	AbsIndex(idx int) int
	CheckStack(n int) bool
	Pop(n int)
	Copy(fromIdx, toIdx int)
	PushValue(idx int)
	Replace(idx int)
	Insert(idx int)
	Remove(idx int)
	Rotate(idx, n int)
	SetTop(idx int)
	// 栈访问方法
	TypeName(tp LuaType) string
	Type(idx int) LuaType
	IsNone(idx int) bool
	IsNil(idx int) bool
	IsNoneOrNil(idx int) bool
	IsBoolean(idx int) bool
	IsInteger(idx int) bool
	IsNumber(idx int) bool
	IsString(idx int) bool
	ToBoolean(idx int) bool
	ToInteger(idx int) int64
	ToIntegerX(idx int) (int64, bool)
	ToNumber(idx int) float64
	ToNumberX(idx int) (float64, bool)
	ToString(idx int) string
	ToStringX(idx int) (string, bool)
	// 压栈方法
	PushNil()
	PushBoolean(b bool)
	PushInteger(n int64)
	PushNumber(n float64)
	PushString(s string)
	// 扩展LuaState接口
	Arith(op ArithOp)                          // 执行算术与按位运算
	Compare(idx1, idx2 int, op CompareOp) bool // 执行比较运算
	Len(idx int)                               // 执行取长度运算
	Concat(n int)                              // 执行字符串凭借运算
	// get方法 (Lua -> stack)
	NewTable()
	CreateTable(nArr, nRec int)
	GetTable(idx int) LuaType
	GetField(idx int, k string) LuaType
	GetI(idx int, i int64) LuaType
	// set方法 (stack -> Lua)
	SetTable(idx int)
	SetField(idx int, k string)
	SetI(idx int, i int64)
	// load方法和call方法 (load and run Lua code)
	Load(chunk []byte, chunkName, mode string) int
	Call(nArgs, nResults int)
	// Go函数相关方法
	PushGoFunction(f GoFunction)
	IsGoFunction(idx int) bool
	ToGoFunction(idx int) GoFunction
	// 全局环境
	PushGlobalTable()
	GetGlobal(name string) LuaType
	SetGlobal(name string)
	Register(name string, f GoFunction)
	// Go闭包支持
	PushGoClosure(f GoFunction, n int)
	// 元编程支持
	GetMetatable(idx int) bool
	SetMetatable(idx int)
	RawLen(idx int) uint
	RawEqual(idx1, idx2 int) bool
	RawGet(idx int) LuaType
	RawSet(idx int)
	RawGetI(idx int, i int64) LuaType
	RawSetI(idx int, i int64)
	// 迭代器支持
	Next(idx int) bool
	// 异常处理支持
	Error() int
	PCall(nArgs, nResults, msgh int) int
	ToPointer(idx int) interface{}
	StringToNumber(s string) bool
	IsFunction(idx int) bool
}

type LuaState interface {
	BasicAPI
	AuxLib
}

// Go函数类型
type GoFunction func(LuaState) int

func LuaUpvalueIndex(i int) int {
	return LUA_REGISTRYINDEX - i
}
