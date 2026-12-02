package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"os"
	"slices"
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

type pair struct{ a, b byte }

func parta(program string) int {
	const pat = "roygbv"
	travel := make(map[pair]int)
	for i := range pat {
		for j := range pat {
			key := pair{pat[i], pat[j]}
			d := 1
			for pat[(i+d)%len(pat)] != pat[j] {
				d++
			}
			travel[key] = d
		}
	}

	var pos, dist int
	for i := range program {
		key := pair{pat[pos], program[i]}
		d := travel[key]
		dist += d
		pos = (pos + d) % len(pat)
	}
	return dist
}

type away struct {
	c byte
	d int
}

func partb(program string) int {
	const pat = "roygbv"
	travel := make(map[byte][]away)
	for i := range pat {
		var aways []away
		for j := range pat {
			d := 1
			for pat[(i+d)%len(pat)] != pat[j] {
				d++
			}
			aways = append(aways, away{pat[j], d})
		}

		slices.SortFunc(aways, func(a, b away) int { return b.d - a.d })
		travel[pat[i]] = aways
	}

	freq := make(map[byte]int)
	for i := range program {
		freq[program[i]]++
	}

	var pos, dist int
	for range len(program) {
		for _, a := range travel[pat[pos]] {
			if freq[a.c] > 0 {
				freq[a.c]--
				dist += a.d
				pos = (pos + a.d) % len(pat)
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
	f, err := os.Open(*inputFile)
	chk(err)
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
