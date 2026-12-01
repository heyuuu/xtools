package pretty

import (
	"go/token"
	"io"
	"reflect"
)

func PrettyPrint(w io.Writer, x any) error {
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
