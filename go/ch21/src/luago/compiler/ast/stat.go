package ast

/*
stat ::=  ‘;’ |

	varlist ‘=’ explist |
	functioncall |
	label |
	break |
	goto Name |
	do block end |
	while exp do block end |
	repeat block until exp |
	if exp then block {elseif exp then block} [else block] end |
	for Name ‘=’ exp ‘,’ exp [‘,’ exp] do block end |
	for namelist in explist do block end |
	function funcname funcbody |
	local function Name funcbody |
	local namelist [‘=’ explist]
*/
type Stat interface{}

type EmptyStat struct{}              // ‘;’ 空语句
type BreakStat struct{ Line int }    // break 跳转指令
type LabelStat struct{ Name string } // ‘::’ Name ‘::’ 标签语句
type GotoStat struct{ Name string }  // goto Name goto语句
type DoStat struct{ Block *Block }   // do block end do语句
type FuncCallStat = FuncCallExp      // functioncall 函数调用语句

// while语句：while exp do block end
type WhileStat struct {
	Exp   Exp
	Block *Block
}

// repeat语句：repeat block until exp
type RepeatStat struct {
	Block *Block
	Exp   Exp
}

// if语句：if exp then block {elseif exp then block} [else block] end
type IfStat struct {
	// 表达式和语句按索引一一对应，索引0处是if-than表达式和块，其余索引处是elseif-than表达式和块
	Exps   []Exp
	Blocks []*Block
}

// 数值for循环语句：
// for Name ‘=’ exp ‘,’ exp [‘,’ exp] do block end
type ForNumStat struct {
	LineOfFor int
	LineOfDo  int
	VarName   string
	InitExp   Exp
	LimitExp  Exp
	StepExp   Exp
	Block     *Block
}

// 通用for循环语句：
// for namelist in explist do block end
// namelist ::= Name {‘,’ Name}
// explist ::= exp {‘,’ exp}
type ForInStat struct {
	LineOfDo int
	NameList []string // 关键字in左侧的标识符列表
	ExpList  []Exp    // 关键字in右侧的表达式列表
	Block    *Block
}

// 局部变量声明语句：
// local namelist [‘=’ explist]
// namelist ::= Name {‘,’ Name}
// explist ::= exp {‘,’ exp}
type LocalVarDeclStat struct {
	LastLine int
	NameList []string // 等号左侧的表达式列表
	ExpList  []Exp    // 等号右侧的表达式列表
}

// 赋值语句：
// varlist ‘=’ explist
// varlist ::= var {‘,’ var}
// var ::=  Name | prefixexp ‘[’ exp ‘]’ | prefixexp ‘.’ Name
type AssignStat struct {
	LastLine int
	VarList  []Exp // 等号左侧的var表达式列表
	ExpList  []Exp // 等号右侧的任意表达式列表
}

// 局部函数定义语句：
// local function Name funcbody
type LocalFuncDefStat struct {
	Name string      // 函数名
	Exp  *FuncDefExp // 函数定义表达式
}
