package pretty

import (
	"bytes"
	"go/parser"
	"go/token"
	"testing"
)

func TestPrint_CompactTree(t *testing.T) {
	src := "package main\n\nfunc a() {}\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	var buf bytes.Buffer
	if err := Print(&buf, fset, file); err != nil {
		t.Fatalf("Print failed: %v", err)
	}

	want := "" +
		"File [1:1-3:12]\n" +
		"  Name: Ident(\"main\")\n" +
		"  Decls[1]:\n" +
		"    FuncDecl [3:1-3:12]\n" +
		"      Name: Ident(\"a\")\n" +
		"      Type: FuncType [3:1-3:9]\n" +
		"        Params: ()\n" +
		"      Body: {}\n"

	if got := buf.String(); got != want {
		t.Fatalf("unexpected output:\n--- got ---\n%s--- want ---\n%s", got, want)
	}
}
