package pretty

import (
	"fmt"
	"go/ast"
	"go/token"
	"io"
	"reflect"
)

// A FieldFilter may be provided to [fprint] to control the output.
type FieldFilter func(name string, value reflect.Value) bool

// NotNilFilter is a [FieldFilter] that returns true for field values
// that are not nil; it returns false otherwise.
func NotNilFilter(_ string, v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return !v.IsNil()
	}
	return true
}

func fprint(w io.Writer, fset *token.FileSet, x any, f FieldFilter) (err error) {
	p := printer{
		output: w,
		fset:   fset,
		filter: f,
		ptrmap: make(map[any]struct{}),
		last:   '\n',
	}

	defer func() {
		if e := recover(); e != nil {
			err = e.(localError).err // re-panics if it's not a localError
		}
	}()

	if x == nil {
		p.printf("nil\n")
		return
	}
	p.print(reflect.ValueOf(x))
	p.printf("\n")
	return
}

type printer struct {
	output io.Writer
	fset   *token.FileSet
	filter FieldFilter
	ptrmap map[any]struct{}
	indent int
	last   byte
}

var indentUnit = []byte("  ")

func (p *printer) Write(data []byte) (n int, err error) {
	var m int
	for i, b := range data {
		if b == '\n' {
			m, err = p.output.Write(data[n : i+1])
			n += m
			if err != nil {
				return
			}
		} else if p.last == '\n' {
			for j := p.indent; j > 0; j-- {
				_, err = p.output.Write(indentUnit)
				if err != nil {
					return
				}
			}
		}
		p.last = b
	}
	if len(data) > n {
		m, err = p.output.Write(data[n:])
		n += m
	}
	return
}

type localError struct {
	err error
}

func (p *printer) printf(format string, args ...any) {
	if _, err := fmt.Fprintf(p, format, args...); err != nil {
		panic(localError{err})
	}
}

func (p *printer) posSuffix(v reflect.Value) string {
	if p.fset == nil {
		return ""
	}
	var node ast.Node
	if v.CanInterface() {
		if n, ok := v.Interface().(ast.Node); ok {
			node = n
		}
	}
	if node == nil && v.CanAddr() && v.Addr().CanInterface() {
		if n, ok := v.Addr().Interface().(ast.Node); ok {
			node = n
		}
	}
	if node == nil || !node.Pos().IsValid() {
		return ""
	}
	start := p.fset.Position(node.Pos())
	if !node.End().IsValid() {
		return fmt.Sprintf(" [%d:%d]", start.Line, start.Column)
	}
	end := p.fset.Position(node.End())
	if start.Line == end.Line && start.Column == end.Column {
		return fmt.Sprintf(" [%d:%d]", start.Line, start.Column)
	}
	return fmt.Sprintf(" [%d:%d-%d:%d]", start.Line, start.Column, end.Line, end.Column)
}

func (p *printer) print(x reflect.Value) {
	if !NotNilFilter("", x) {
		p.printf("nil")
		return
	}

	switch x.Kind() {
	case reflect.Interface:
		p.print(x.Elem())

	case reflect.Pointer:
		ptr := x.Interface()
		if _, exists := p.ptrmap[ptr]; exists {
			p.printf("<cycle>")
			return
		}
		p.ptrmap[ptr] = struct{}{}
		p.print(x.Elem())

	case reflect.Map:
		if x.Len() == 0 {
			p.printf("{}")
			return
		}
		p.printf("%s[%d]:", x.Type(), x.Len())
		p.indent++
		for _, key := range x.MapKeys() {
			p.printf("\n")
			p.print(key)
			p.printf(": ")
			p.print(x.MapIndex(key))
		}
		p.indent--

	case reflect.Array, reflect.Slice:
		if s, ok := x.Interface().([]byte); ok {
			p.printf("%#q", s)
			return
		}
		if x.Len() == 0 {
			p.printf("[]")
			return
		}
		p.printf("[%d]:", x.Len())
		p.indent++
		for i, n := 0, x.Len(); i < n; i++ {
			p.printf("\n")
			p.print(x.Index(i))
		}
		p.indent--

	case reflect.Struct:
		p.printStruct(x)

	default:
		v := x.Interface()
		switch v := v.(type) {
		case string:
			p.printf("%q", v)
			return
		case token.Pos:
			if p.fset != nil {
				p.printf("%s", p.fset.Position(v))
				return
			}
		}
		p.printf("%v", v)
	}
}

func (p *printer) printStruct(x reflect.Value) {
	// 常见叶子节点与空容器单行内联
	switch v := x.Interface().(type) {
	case ast.Ident:
		p.printf("Ident(%q)", v.Name)
		return
	case ast.BasicLit:
		p.printf("BasicLit(%s %s)", v.Kind, v.Value)
		return
	case ast.FieldList:
		if len(v.List) == 0 {
			p.printf("()")
			return
		}
	case ast.BlockStmt:
		if len(v.List) == 0 {
			p.printf("{}")
			return
		}
	}

	t := x.Type()
	skipField := ""

	// 节点头部：去掉 ast. 包前缀，二元/一元表达式把 Op 提升到节点头
	switch v := x.Interface().(type) {
	case ast.BinaryExpr:
		p.printf("%s(%s)%s", t.Name(), v.Op, p.posSuffix(x))
		skipField = "Op"
	case ast.UnaryExpr:
		p.printf("%s(%s)%s", t.Name(), v.Op, p.posSuffix(x))
		skipField = "Op"
	default:
		p.printf("%s%s", t.Name(), p.posSuffix(x))
	}

	p.indent++
	for i, n := 0, t.NumField(); i < n; i++ {
		name := t.Field(i).Name
		if !ast.IsExported(name) || name == skipField {
			continue
		}
		value := x.Field(i)
		if p.filter != nil && !p.filter(name, value) {
			continue
		}

		p.printf("\n")
		// 非空切片字段直接写 Name[N]:，避免 Name: [N]:
		if value.Kind() == reflect.Slice && value.Len() > 0 {
			if _, isBytes := value.Interface().([]byte); !isBytes {
				p.printf("%s[%d]:", name, value.Len())
				p.indent++
				for j, m := 0, value.Len(); j < m; j++ {
					p.printf("\n")
					p.print(value.Index(j))
				}
				p.indent--
				continue
			}
		}

		p.printf("%s: ", name)
		p.print(value)
	}
	p.indent--
}
