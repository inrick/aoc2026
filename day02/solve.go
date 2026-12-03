package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"os"
)

const (
	pat = "roygbv"
	N   = len(pat)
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

func findNext(i int, c byte) int {
	for j := range N {
		if pat[(i+j+1)%N] == c {
			return j + 1
		}
	}
	return 0
}

func parta(program string) int {
	var pos, dist int
	for i := range program {
		d := findNext(pos, program[i])
		dist += d
		pos = (pos + d) % N
	}
	return dist
}

func partb(program string) int {
	freq := make(map[byte]int)
	for i := range program {
		freq[program[i]]++
	}

	var pos, dist int
	for range len(program) {
		for n := range N {
			d := N - n
			c := pat[(pos+d)%N]
			if freq[c] > 0 {
				freq[c]--
				dist += d
				pos = (pos + d) % N
				break
			}
		}
	}
	return dist
}

func solve(r io.Reader) (int, int) {
	sc := bufio.NewScanner(r)
	var program string
	for sc.Scan() {
		program = sc.Text()
	}
	chk(sc.Err())
	return parta(program), partb(program)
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
		wa, wb := 3400, 5599
		if a != wa || b != wb {
			log.Fatalf("unexpected answers (%d, %d) != (%d, %d)", a, b, wa, wb)
		}
	}
}
