/***************************************************
 * FiberScript - A new web language language with
 * a new rendering engine.
 *
 * Copyright (c) 2026-present FiberScript authors.
 * Licensed under the Apache License, Version 2.0.
 * See the LICENSE file for details.
 *
 * Issues: <https://github.com/nazmus-sadat9/velocity/issues>
 ***************************************************/

package main

import (
	"fmt"
	//"os"
	"velocity/src/lexer"
	"velocity/src/token"
)

func main() {

	/*
	if len(os.Args) < 2 {
		fmt.Println("Usage: fiber help.")
		os.Exit(1)
	}

	switch os.Args[2] {
	case "help":  // help commands
		fmt.Println("Help")

	case "version":  // version command
		fmt.Println("version: 0.1.0")

	case "run": // run the command
		fmt.Println("run")
	
	default:
		fmt.Printf("Unknown command: \"%s\" Usage help.\n", os.Args[1])
		os.Exit(1)
	}
	*/

	// test the lexer
	l := lexer.New("let x = 10")
	for {
		tok := l.NextToken()
		fmt.Println(tok.Type, tok.Literal)
		if tok.Type == token.EOF {
			break
		}
	}
}
