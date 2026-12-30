//go:build !js

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "run":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "plank run needs a file")
			os.Exit(2)
		}
		src, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "plank: %v\n", err)
			os.Exit(1)
		}
		out, _, err := runSource(string(src))
		if out != "" {
			fmt.Print(out)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "plank: %v\n", err)
			os.Exit(1)
		}

	case "dump":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "plank dump needs a file")
			os.Exit(2)
		}
		src, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "plank: %v\n", err)
			os.Exit(1)
		}
		prog, err := Parse(string(src))
		if err != nil {
			fmt.Fprintf(os.Stderr, "plank: %v\n", err)
			os.Exit(1)
		}
		c, err := Compile(prog)
		if err != nil {
			fmt.Fprintf(os.Stderr, "plank: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(c.Disassemble())

	case "repl":
		fmt.Println("plank repl — type a line and press enter. ctrl-d to leave.")
		var lines []string
		shown := 0
		sc := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("plank> ")
			if !sc.Scan() {
				fmt.Println()
				return
			}
			line := sc.Text()
			if strings.TrimSpace(line) == "" {
				continue
			}
			if line == "quit" || line == "exit" {
				return
			}
			try := append(append([]string{}, lines...), line)
			out, _, err := runSource(strings.Join(try, "\n"))
			if err != nil {
				fmt.Printf("  %v\n", err)
				continue
			}
			lines = try
			all := strings.Split(strings.TrimRight(out, "\n"), "\n")
			for i := shown; i < len(all); i++ {
				if all[i] != "" {
					fmt.Printf("  %s\n", all[i])
				}
			}
			if out != "" {
				shown = len(all)
			}
		}

	case "version":
		fmt.Println("plank 1.0")

	default:
		usage()
		os.Exit(2)
	}
}
