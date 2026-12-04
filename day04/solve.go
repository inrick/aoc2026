package main

import (
	"bufio"
	"bytes"
	"flag"
	"io"
	"log"
	"os"
)

func chk(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func must[T any](t T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return t
}

func minInstrLen(instr []byte) int {
	test := make([]byte, len(instr))
Search:
	for n := 1; n < len(instr); n++ {
		clear(test)
		for i, c := range instr {
			if c != '?' {
				switch {
				case test[i%n] == 0:
					test[i%n] = c
				case c != test[i%n]:
					continue Search
				}
			}
		}
		return n
	}
	return len(instr)
}

func parta(input [][]byte) int {
	N := 0
	for _, instr := range input {
		N += minInstrLen(instr)
	}
	return N
}

func partb(input [][]byte) int {
	var fullInput []byte
	for _, bb := range input {
		fullInput = append(fullInput, bb...)
	}
	return minInstrLen(fullInput)
}

func solve(r io.Reader) (int, int) {
	sc := bufio.NewScanner(r)
	var input [][]byte
	for sc.Scan() {
		input = append(input, bytes.Clone(sc.Bytes()))
	}
	chk(sc.Err())
	return parta(input), partb(input)
}

func main() {
	log.SetFlags(0)
	inputFile := flag.String("i", "input", "input file")
	flag.Parse()
	f := must(os.Open(*inputFile))
	defer f.Close()

	a, b := solve(f)
	log.Printf("a) %d\n", a)
	log.Printf("b) %d\n", b)

	if *inputFile == "input" {
		wa, wb := 8221, 1837
		if a != wa || b != wb {
			log.Fatalf("unexpected answers (%d, %d) != (%d, %d)", a, b, wa, wb)
		}
	}
}
