package ast

// chunk ::= block
// type Chunk *Block

// block ::= {stat} [retstat]
// retstat ::= return [explist] [‘;’]
// explist ::= exp {‘,’ exp}
type Block struct {
	LastLine int    // 代码块的末尾行号
	Stats    []Stat // 语句序列
	RetExps  []Exp  // 返回语句里的表达式序列
}
