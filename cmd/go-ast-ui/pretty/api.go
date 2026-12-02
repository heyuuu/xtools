// Package pretty 提供精简的纯文本 AST 打印：
// 去掉冗余符号（行号、大括号、*ast. 前缀），过滤 nil / 零值 / Obj / Scope / token.Pos，
// 将节点位置折叠到行尾，并对常见叶子与空容器做单行内联。
package pretty

import (
	"go/ast"
	"go/token"
	"io"
	"reflect"
)

// Print 把 AST 节点 x 以精简的缩进树格式写入 w。
// fset 非空时，在复合节点行尾附加 [行:列-行:列] 源码范围。
func Print(w io.Writer, fset *token.FileSet, x any) error {
	return fprint(w, fset, x, prettyFieldFilter)
}

var prettyFieldFilter FieldFilter = func(name string, value reflect.Value) bool {
	if name == "Unresolved" {
		return false
	}

	if !NotNilFilter(name, value) {
		return false
	}

	switch value.Interface().(type) {
	case token.Pos, *ast.Object, *ast.Scope:
		return false
	}

	switch value.Kind() {
	case reflect.String:
		return value.Len() > 0
	case reflect.Slice, reflect.Map:
		return value.Len() > 0
	}

	return true
}
