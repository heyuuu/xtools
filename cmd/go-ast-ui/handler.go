package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"

	"xtools/cmd/go-ast-ui/pretty"
)

type ParseInput struct {
	Input string `json:"input" binding:"required"`
	Raw   bool   `json:"raw"`
}

type ParseOutput struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

func handleParse(input ParseInput) (*ParseOutput, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", input.Input, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if input.Raw {
		err = ast.Fprint(&buf, nil, file, ast.NotNilFilter)
	} else {
		err = pretty.Print(&buf, fset, file)
	}
	if err != nil {
		return nil, err
	}

	return &ParseOutput{
		Input:  input.Input,
		Output: buf.String(),
	}, nil
}
