package ast

import (
	"bytes"
	"github.com/BobdaProgrammer/bolt/token"
	"reflect"
	"strings"
)

func IsNil(v any) bool {
	if v == nil {
		return true
	}

	rv := reflect.ValueOf(v)

	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Map,
		reflect.Slice, reflect.Func, reflect.Chan:
		return rv.IsNil()
	default:
		return false
	}
}

func SafeString(n Node) (result string, fine bool) {
	if IsNil(n) {
		return "<nil>", false
	}

	defer func() {
		if recover() != nil {
			fine = false
			result = "<invalid>"
		}
	}()

	return n.String(), true
}

type Node interface {
	TokenLiteral() string
	String() string
	Line() int
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	ExpressionNode()
}

type Program struct {
	Statements []Statement
}

func (p *Program) Line() int { return -1 }

func (p *Program) String() string {
	var out bytes.Buffer

	for _, s := range p.Statements {
		if s != nil {
			out.WriteString(s.String())
		}
	}

	return out.String()
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	} else {
		return ""
	}
}

type ContinueStatement struct {
	LineNum int
	Token   token.Token
}

func (cs *ContinueStatement) String() string {
	return "continue"
}

func (cs *ContinueStatement) statementNode()       {}
func (cs *ContinueStatement) Line() int            { return cs.LineNum }
func (cs *ContinueStatement) TokenLiteral() string { return cs.Token.Literal }

type BreakStatement struct {
	LineNum int
	Token   token.Token
}

func (ls *BreakStatement) String() string {
	return "break"
}

func (ls *BreakStatement) statementNode()       {}
func (ls *BreakStatement) Line() int            { return ls.LineNum }
func (ls *BreakStatement) TokenLiteral() string { return ls.Token.Literal }

type LetStatement struct {
	LineNum int
	Token   token.Token
	Left    Expression
	Value   Expression
}

func (ls *LetStatement) String() string {
	var out bytes.Buffer

	out.WriteString(ls.TokenLiteral() + " ")
	out.WriteString(ls.Left.String())
	out.WriteString(" = ")

	if ls.Value != nil {
		out.WriteString(ls.Value.String())
	}

	out.WriteString(";")
	return out.String()
}
func (ls *LetStatement) statementNode()       {}
func (ls *LetStatement) Line() int            { return ls.LineNum }
func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }

type AssignExpression struct {
	LineNum int
	Token   token.Token
	Left    Expression
	Value   Expression
}

func (as *AssignExpression) String() string {
	var out bytes.Buffer

	out.WriteString(as.Left.String())
	out.WriteString(" = ")

	if as.Value != nil {
		out.WriteString(as.Value.String())
	}

	out.WriteString(";")
	return out.String()
}
func (as *AssignExpression) ExpressionNode()      {}
func (as *AssignExpression) Line() int            { return as.LineNum }
func (as *AssignExpression) TokenLiteral() string { return as.Token.Literal }

type Identifier struct {
	LineNum int
	Token   token.Token
	Value   string
}

func (i *Identifier) String() string {
	return i.Value
}
func (i *Identifier) ExpressionNode()      {}
func (i *Identifier) Line() int            { return i.LineNum }
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }

type ReturnStatement struct {
	LineNum      int
	Token        token.Token
	ReturnValues []Expression
}

func (rs *ReturnStatement) String() string {
	var out bytes.Buffer

	out.WriteString(rs.TokenLiteral() + " ")
	if rs.ReturnValues != nil {
		for _, rv := range rs.ReturnValues {
			out.WriteString(rv.String())
		}
	}

	out.WriteString(";")
	return out.String()
}
func (rs *ReturnStatement) statementNode()       {}
func (rs *ReturnStatement) Line() int            { return rs.LineNum }
func (rs *ReturnStatement) TokenLiteral() string { return rs.Token.Literal }

type ExpressionStatement struct {
	LineNum    int
	Token      token.Token
	Expression Expression
}

func (es *ExpressionStatement) String() string {
	if es.Expression != nil {
		return es.Expression.String()
	}
	return ""
}
func (es *ExpressionStatement) statementNode()       {}
func (es *ExpressionStatement) Line() int            { return es.LineNum }
func (es *ExpressionStatement) TokenLiteral() string { return es.Token.Literal }

type IntegerLiteral struct {
	LineNum int
	Token   token.Token
	Value   int64
}

func (il *IntegerLiteral) String() string {
	return il.Token.Literal
}

func (il *IntegerLiteral) ExpressionNode()      {}
func (il *IntegerLiteral) Line() int            { return il.LineNum }
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }

type FloatLiteral struct {
	LineNum int
	Token   token.Token
	Value   float64
}

func (fl *FloatLiteral) String() string       { return fl.Token.Literal }
func (fl *FloatLiteral) ExpressionNode()      {}
func (fl *FloatLiteral) Line() int            { return fl.LineNum }
func (fl *FloatLiteral) TokenLiteral() string { return fl.Token.Literal }

type PrefixExpression struct {
	LineNum  int
	Token    token.Token
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) ExpressionNode() {}
func (pe *PrefixExpression) Line() int       { return pe.LineNum }

func (pe *PrefixExpression) TokenLiteral() string { return pe.Token.Literal }
func (pe *PrefixExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(" + pe.Operator + pe.Right.String() + ")")

	return out.String()
}

type InfixExpression struct {
	LineNum  int
	Token    token.Token
	Operator string
	Left     Expression
	Right    Expression
}

func (ie *InfixExpression) ExpressionNode()      {}
func (ie *InfixExpression) Line() int            { return ie.LineNum }
func (ie *InfixExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *InfixExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(" + ie.Left.String() + " " + ie.Operator + " " + ie.Right.String() + ")")
	return out.String()
}

type Boolean struct {
	LineNum int
	Token   token.Token
	Value   bool
}

func (b *Boolean) ExpressionNode()      {}
func (b *Boolean) Line() int            { return b.LineNum }
func (b *Boolean) TokenLiteral() string { return b.Token.Literal }
func (b *Boolean) String() string {
	return b.TokenLiteral()
}

type IfExpression struct {
	LineNum     int
	Token       token.Token
	Condition   Expression
	Consequence *BlockStatement
	Alternative *IfExpression
}

func (ie *IfExpression) ExpressionNode() {}
func (ie *IfExpression) Line() int       { return ie.LineNum }

func (ie *IfExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IfExpression) String() string {
	var out bytes.Buffer
	out.WriteString("if")
	if ie.Condition != nil {
		out.WriteString(ie.Condition.String())
	}
	out.WriteString("{")
	out.WriteString(ie.Consequence.String())
	out.WriteString("}")
	if ie.Alternative != nil {
		curr := ie.Alternative
		for {
			if curr.Alternative != nil {
				out.WriteString("else if ")
				if curr.Condition != nil {
					out.WriteString(curr.Condition.String())
				}
				out.WriteString("{")
				out.WriteString(curr.Consequence.String())
				out.WriteString("}")
				curr = curr.Alternative
			} else {
				out.WriteString("else { ")
				out.WriteString(curr.Consequence.String() + " }")
				break
			}
		}
	}
	return out.String()
}

type BlockStatement struct {
	LineNum    int
	Token      token.Token
	Statements []Statement
}

func (bs *BlockStatement) statementNode()       {}
func (bs *BlockStatement) Line() int            { return bs.LineNum }
func (bs *BlockStatement) TokenLiteral() string { return bs.Token.Literal }
func (bs *BlockStatement) String() string {
	var out bytes.Buffer

	for i, s := range bs.Statements {
		ext := "\n"
		if i == len(bs.Statements)-1 {
			ext = ""
		}
		out.WriteString(s.String() + ext)
	}

	return out.String()
}

type FunctionLiteral struct {
	LineNum    int
	Token      token.Token
	Parameters []*FunctionParameter
	Body       *BlockStatement
}

func (fl *FunctionLiteral) ExpressionNode()      {}
func (fl *FunctionLiteral) Line() int            { return fl.LineNum }
func (fl *FunctionLiteral) TokenLiteral() string { return fl.Token.Literal }
func (fl *FunctionLiteral) String() string {
	var out bytes.Buffer
	params := []string{}
	for _, p := range fl.Parameters {
		params = append(params, p.String())
	}

	out.WriteString(fl.TokenLiteral())
	out.WriteString("(")
	out.WriteString(strings.Join(params, ","))
	out.WriteString(")")
	out.WriteString("{\n    " + strings.Join(strings.Split(fl.Body.String(), "\n"), "\n    ") + "\n}")

	return out.String()
}

type FunctionParameter struct {
	LineNum int
	Token   token.Token
	Id      *Identifier
	Ref     bool // Is it a reference? ('&')
}

func (fp *FunctionParameter) ExpressionNode()      {}
func (fp *FunctionParameter) Line() int            { return fp.LineNum }
func (fp *FunctionParameter) TokenLiteral() string { return fp.Token.Literal }
func (fp *FunctionParameter) String() string {
	pref := "&"
	if !fp.Ref {
		pref = ""
	}

	return pref + fp.Id.String()
}

type CallExpression struct {
	LineNum   int
	Token     token.Token
	Function  Expression // Identifier or FunctionLiteral
	Arguments []Expression
}

func (ce *CallExpression) ExpressionNode() {}
func (ce *CallExpression) Line() int       { return ce.LineNum }

func (ce *CallExpression) TokenLiteral() string { return ce.Token.Literal }

func (ce *CallExpression) String() string {
	var out bytes.Buffer
	args := []string{}

	for _, a := range ce.Arguments {
		args = append(args, a.String())
	}

	out.WriteString(ce.Function.String())
	out.WriteString("(")
	out.WriteString(strings.Join(args, ", "))
	out.WriteString(")")
	return out.String()
}

type StringLiteral struct {
	LineNum int
	Token   token.Token
	Value   string
}

func (sl *StringLiteral) ExpressionNode()      {}
func (sl *StringLiteral) Line() int            { return sl.LineNum }
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) String() string       { return "\"" + sl.TokenLiteral() + "\"" }

type ArrayLiteral struct {
	LineNum  int
	Token    token.Token
	Elements []Expression
}

func (al *ArrayLiteral) ExpressionNode()      {}
func (al *ArrayLiteral) Line() int            { return al.LineNum }
func (al *ArrayLiteral) TokenLiteral() string { return al.Token.Literal }
func (al *ArrayLiteral) String() string {
	var out bytes.Buffer
	elements := []string{}

	for _, el := range al.Elements {
		elements = append(elements, el.String())
	}

	out.WriteString("[")
	out.WriteString(strings.Join(elements, ", "))
	out.WriteString("]")

	return out.String()
}

type IndexExpression struct {
	LineNum int
	Token   token.Token
	Left    Expression
	Index   Expression
}

func (ie *IndexExpression) ExpressionNode()      {}
func (ie *IndexExpression) Line() int            { return ie.LineNum }
func (ie *IndexExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IndexExpression) String() string {
	return "(" + ie.Left.String() + "[" + ie.Index.String() + "])"
}

type IndexAssignExpression struct {
	LineNum int
	Token   token.Token
	Left    Expression
	Index   Expression
	Value   Expression
}

func (ie *IndexAssignExpression) ExpressionNode()      {}
func (ie *IndexAssignExpression) Line() int            { return ie.LineNum }
func (ie *IndexAssignExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IndexAssignExpression) String() string {
	return ie.Left.String() + "[" + ie.Index.String() + "] = " + ie.Value.String()
}

type SliceExpression struct {
	LineNum    int
	Token      token.Token
	Left       Expression
	IndexStart Expression
	IndexEnd   Expression
}

func (se *SliceExpression) ExpressionNode()      {}
func (se *SliceExpression) Line() int            { return se.LineNum }
func (se *SliceExpression) TokenLiteral() string { return se.Token.Literal }
func (se *SliceExpression) String() string {
	return se.Left.String() + "[" + se.IndexStart.String() + ":" + se.IndexEnd.String() + "]"
}

type HashLiteral struct {
	LineNum int
	Token   token.Token
	Pairs   map[Expression]Expression
}

func (hl *HashLiteral) ExpressionNode()      {}
func (hl *HashLiteral) Line() int            { return hl.LineNum }
func (hl *HashLiteral) TokenLiteral() string { return hl.Token.Literal }
func (hl *HashLiteral) String() string {
	pairs := []string{}
	for key, val := range hl.Pairs {
		pairs = append(pairs, key.String()+" : "+val.String())
	}

	return "{" + strings.Join(pairs, ", ") + "}"
}

type ForExpression struct {
	LineNum     int
	Token       token.Token
	Condition   Expression
	Consequence *BlockStatement
}

func (fe *ForExpression) ExpressionNode()      {}
func (fe *ForExpression) Line() int            { return fe.LineNum }
func (fe *ForExpression) TokenLiteral() string { return fe.Token.Literal }
func (fe *ForExpression) String() string {
	return "for " + fe.Condition.String() + "{\n" + fe.Consequence.String() + "\n}"
}

type RangeExpression struct {
	LineNum int
	Token   token.Token
	Val1    *Identifier
	Val2    *Identifier
	Ranging Expression
}

func (re *RangeExpression) ExpressionNode()      {}
func (re *RangeExpression) Line() int            { return re.LineNum }
func (re *RangeExpression) TokenLiteral() string { return re.Token.Literal }
func (re *RangeExpression) String() string {
	val2str := ""
	if re.Val2 != nil {
		val2str = ", " + re.Val2.String()
	}
	return re.Val1.String() + val2str + " = range " + re.Ranging.String()
}

type StructType struct {
	LineNum int
	Token   token.Token
	Name    *Identifier
	Fields  []*Identifier
}

func (st *StructType) statementNode()       {}
func (st *StructType) Line() int            { return st.LineNum }
func (st *StructType) TokenLiteral() string { return st.Token.Literal }
func (st *StructType) String() string {
	fields := []string{}
	for _, f := range st.Fields {
		fields = append(fields, f.Value)
	}
	return "struct " + st.Name.Value + " {\n   " + strings.Join(fields, ",\n   ") + "\n}"
}

type StructInstantiation struct {
	LineNum int
	Token   token.Token
	Left    Expression
	Fields  map[*Identifier]Expression
}

func (si *StructInstantiation) ExpressionNode()      {}
func (si *StructInstantiation) Line() int            { return si.LineNum }
func (si *StructInstantiation) TokenLiteral() string { return si.Token.Literal }
func (si *StructInstantiation) String() string {
	fields := []string{}
	for id, val := range si.Fields {
		fields = append(fields, id.Value+" : "+val.String())
	}
	return si.Left.String() + " { " + strings.Join(fields, ", ") + "}"
}

type FieldAccess struct {
	LineNum int
	Token   token.Token
	Left    Expression
	Right   Expression
}

func (fa *FieldAccess) ExpressionNode()      {}
func (fa *FieldAccess) Line() int            { return fa.LineNum }
func (fa *FieldAccess) TokenLiteral() string { return fa.Token.Literal }
func (fa *FieldAccess) String() string {
	if fa.Left != nil && fa.Right != nil {
		return fa.Left.String() + "." + fa.Right.String()
	} else {
		return ""
	}
}

type ImportStatement struct {
	LineNum int
	Token   token.Token
	Value   string
}

func (is *ImportStatement) statementNode()       {}
func (is *ImportStatement) Line() int            { return is.LineNum }
func (is *ImportStatement) TokenLiteral() string { return is.Token.Literal }
func (is *ImportStatement) String() string       { return "import " + is.Value }

type PubStatement struct {
	LineNum int
	Token   token.Token
	Stmt    Statement
}

func (p *PubStatement) statementNode()       {}
func (p *PubStatement) Line() int            { return p.LineNum }
func (p *PubStatement) TokenLiteral() string { return p.Token.Literal }
func (p *PubStatement) String() string       { return "pub " + p.Stmt.String() }

type StructTypeConversion struct {
	Token   token.Token
	LineNum int
	StType  Expression
	Left    Expression
}

func (st *StructTypeConversion) ExpressionNode()      {}
func (st *StructTypeConversion) Line() int            { return st.LineNum }
func (st *StructTypeConversion) TokenLiteral() string { return st.Token.Literal }
func (st *StructTypeConversion) String() string {
	return st.Left.String() + " as " + st.StType.String()
}

type Null struct {
	Token   token.Token
	LineNum int
}

func (n *Null) ExpressionNode()      {}
func (n *Null) Line() int            { return n.LineNum }
func (n *Null) TokenLiteral() string { return n.Token.Literal }
func (n *Null) String() string       { return "null" }

type SwitchExpression struct {
	Token      token.Token
	LineNum    int
	SwitchItem Expression
	Cases      []*SwitchCase
}

func (se *SwitchExpression) ExpressionNode()      {}
func (se *SwitchExpression) Line() int            { return se.LineNum }
func (se *SwitchExpression) TokenLiteral() string { return se.Token.Literal }
func (se *SwitchExpression) String() string {
	cases := []string{}
	for _, cas := range se.Cases {
		cases = append(cases, cas.String())
	}
	return "switch " + se.SwitchItem.String() + "{\n" + strings.Join(cases, "\n") + "\n}"
}

type SwitchCase struct {
	Token       token.Token
	LineNum     int
	Condition   Expression
	Consequence *BlockStatement
}

func (sc *SwitchCase) ExpressionNode()      {}
func (sc *SwitchCase) Line() int            { return sc.LineNum }
func (sc *SwitchCase) TokenLiteral() string { return sc.Token.Literal }
func (sc *SwitchCase) String() string {
	return "case " + sc.Condition.String() + ":" + sc.Consequence.String()
}

type Defer struct {
	Token   token.Token
	LineNum int
	Exp     Expression
}

func (d *Defer) ExpressionNode()      {}
func (d *Defer) Line() int            { return d.LineNum }
func (d *Defer) TokenLiteral() string { return d.Token.Literal }
func (d *Defer) String() string {
	return "defer " + d.Exp.String()
}
