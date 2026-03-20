package main

import (
	"github.com/ynlmz/cpat/cmd"
	"github.com/ynlmz/cpat/internal/clipboard"
)

func main() {
	cmd.Execute(clipboard.New())
}
