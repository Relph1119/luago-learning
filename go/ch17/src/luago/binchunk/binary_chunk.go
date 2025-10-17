package binchunk

type binaryChunk struct {
	header                  // 头部
	sizeUpvalues byte       // 主函数的Upvalue数量
	mainFunc     *Prototype // 主函数原型
}

type header struct {
	signature       [4]byte
	version         byte
	format          byte
	luacData        [6]byte
	cintSize        byte
	instructionSize byte
	luaIntegerSize  byte
	luaNumberSize   byte
	luacInt         int64
	luacNum         float64
}

const (
	LUA_SIGNATURE    = "\x1bLua"
	LUAC_VERSION     = 0x53
	LUAC_FORMAT      = 0
	LUAC_DATA        = "\x19\x93\r\n\x1a\n"
	CINT_SIZE        = 4
	CSIZET_SIZE      = 8
	INSTRUCTION_SIZE = 4
	LUA_INTEGER_SIZE = 8
	LUA_NUMBER_SIZE  = 8
	LUAC_INT         = 0x5678
	LUAC_NUM         = 370.5
)

type Prototype struct {
	Source          string // 源文件名
	LineDefined     uint32 // 起始行号
	LastLineDefined uint32 // 终止行号
	NumParams       byte   // 固定参数个数
	IsVararg        byte   // 是否是可变参数
	MaxStackSize    byte   // 运行函数所必要的寄存器数量（栈结构）
	Code            []uint32
	Constants       []interface{} // 常量表
	Upvalues        []Upvalue
	Protos          []*Prototype
	LineInfo        []uint32 // 调试信息：行号表
	LocVars         []LocVar // 调试信息：局部变量表
	UpvalueNames    []string // 调试信息：upvalue名列表
}

const (
	TAG_NIL       = 0x00 // nil
	TAG_BOOLEAN   = 0x01 // boolean
	TAG_NUMBER    = 0x03 // Lua浮点数
	TAG_INTEGER   = 0x13 // Lua整数
	TAG_SHORT_STR = 0x04 // 短字符串
	TAG_LONG_STR  = 0x14 // 长字符串
)

type Upvalue struct {
	Instack byte
	Idx     byte
}

type LocVar struct {
	VarName string // 变量名
	StartPC uint32 // 起始指令索引
	EndPC   uint32 // 终止指令索引
}

// 解析为函数原型
func Undump(data []byte) *Prototype {
	reader := &reader{data}
	reader.checkHeader()        // 校验头部
	reader.readByte()           // 跳过Upvalue数量
	return reader.readProto("") // 读取函数原型
}

func IsBinaryChunk(data []byte) bool {
	return len(data) > 4 &&
		string(data[:4]) == LUA_SIGNATURE
}
