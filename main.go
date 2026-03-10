package main

import (
	"flag"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
)

func countAutoSemicolons(filename string) (int, error) {
	src, err := os.ReadFile(filename)
	if err != nil {
		return 0, err
	}

	fset := token.NewFileSet()
	file := fset.AddFile(filename, fset.Base(), len(src))

	var s scanner.Scanner
	s.Init(file, src, nil, scanner.ScanComments)

	count := 0

	for {
		_, tok, _ := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.SEMICOLON {
			count++
		}
	}

	return count, nil
}

func main() {
	onlyTotal := flag.Bool("total", false, "print only total count")
	verbose := flag.Bool("v", false, "print per-file counts")

	flag.Parse()

	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "usage: semicolons [flags] <file.go> [files...]\n")
		flag.PrintDefaults()
		return
	}

	total := 0

	for _, file := range files {
		n, err := countAutoSemicolons(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", file, err)
			continue
		}

		if *verbose || !*onlyTotal {
			fmt.Printf("%s: %d\n", file, n)
		}

		total += n
	}

	if *onlyTotal || len(files) > 1 {
		fmt.Printf("total: %d\n", total)
	}
}
