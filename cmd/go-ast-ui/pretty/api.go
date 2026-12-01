// Package pretty 提供精简的 AST 打印：在复制自 go/ast 的打印器（printer.go）基础上
// 过滤 nil 字段与 token.Pos 位置信息，并把 Ident 压缩为单行。
package pretty

import (
	"go/token"
	"io"
	"reflect"
)

// Print 把 AST 节点 x 以精简格式写入 w。
func Print(w io.Writer, x any) error {
	return fprint(w, nil, x, prettyFieldFilter)
}

var prettyFieldFilter FieldFilter = func(name string, value reflect.Value) bool {
	if !NotNilFilter(name, value) {
		return false
	}

	if _, ok := value.Interface().(token.Pos); ok {
		return false
	}

	return true
}
