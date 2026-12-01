package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
)

var inputFile = flag.String("i", "input", "input file")

type pair struct{ x, y int }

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

func solve(r io.Reader) (int, int) {
	sc := bufio.NewScanner(r)
	var input []int
	for sc.Scan() {
		n := must(strconv.Atoi(sc.Text()))
		input = append(input, n)
	}
	chk(sc.Err())

	freq := make(map[int]int)
	for _, n := range input {
		freq[n]++
	}
	pairs := make([]pair, 0, len(freq))
	for k, v := range freq {
		pairs = append(pairs, pair{k, v})
	}
	slices.SortFunc(pairs, func(a, b pair) int { return a.y - b.y })

	Na, Nb := 1, 1
	for i := range 3 {
		Na *= pairs[len(pairs)-1-i].x
		Nb *= pairs[i].x
	}

	return Na, Nb
}

func main() {
	log.SetFlags(0)
	flag.Parse()
	f := must(os.Open(*inputFile))
	defer f.Close()

	a, b := solve(f)
	log.Printf("a) %d\n", a)
	log.Printf("b) %d\n", b)

	if *inputFile == "input" {
		wa, wb := 134626765, 220355787
		if a != wa || b != wb {
			log.Fatalf("unexpected answers (%d, %d) != (%d, %d)", a, b, wa, wb)
		}
	}
}
