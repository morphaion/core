package ast

// Op is an operator of an expression.
type Op uint8

const (
	OpOr Op = iota + 1
	OpAnd
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpEq
	OpNotEq
	OpLt
	OpLtEq
	OpGt
	OpGtEq
	OpWithin // X within d of Path
	OpFor    // X for d
)

var opText = [...]string{
	OpOr: "or", OpAnd: "and", OpAdd: "+", OpSub: "-", OpMul: "*", OpDiv: "/",
	OpEq: "=", OpNotEq: "!=", OpLt: "<", OpLtEq: "<=", OpGt: ">", OpGtEq: ">=",
	OpWithin: "within", OpFor: "for",
}

// String returns the operator as it is written.
func (o Op) String() string {
	if int(o) < len(opText) && opText[o] != "" {
		return opText[o]
	}
	return "?"
}
