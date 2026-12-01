package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"os"
)

var inputFile = flag.String("i", "input", "input file")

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

func parta() int {
	N := 0
	return N
}

func partb() int {
	N := 0
	return N
}

func solve(r io.Reader) (int, int) {
	sc := bufio.NewScanner(r)
	var input []string
	for sc.Scan() {
		input = append(input, sc.Text())
	}
	chk(sc.Err())
	log.Printf("%#v", input)
	return parta(), partb()
}

func main() {
	log.SetFlags(0)
	flag.Parse()
	f, err := os.Open(*inputFile)
	chk(err)
	defer f.Close()

	a, b := solve(f)
	log.Printf("a) %d\n", a)
	log.Printf("b) %d\n", b)

	//if *inputFile == "input" {
	//    wa, wb := 0, 0
	//    if a != wa || b != wb {
	//        log.Fatalf("unexpected answers (%d, %d) != (%d, %d)", a, b, wa, wb)
	//    }
	//}
}
