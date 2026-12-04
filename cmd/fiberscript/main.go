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
	"os"
)

func main() {
	switch os.Args[1] {
	case "help": // help commands
		fmt.Println("Help");

	case "version": // version command
		fmt.Println("version: 0.1.0");

	case "run": // run the command
		// empty for now
	}
}
