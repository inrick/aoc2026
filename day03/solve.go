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

type Grid [][]byte

func (g Grid) Width() int  { return len(g[0]) }
func (g Grid) Height() int { return len(g) }

func (g Grid) At(y, x int) byte {
	if 0 <= y && y < g.Height() && 0 <= x && x < g.Width() {
		return g[y][x]
	}
	return 0
}

func parta(grid Grid) int {
	N := 0
	for i := range grid {
		for j := range grid[i] {
			if grid.At(i, j) == '#' {
				for k := j + 1; k < grid.Width(); k++ {
					d := k - j
					if grid.At(i, k) == '#' && grid.At(i+d, j) == '#' && grid.At(i+d, k) == '#' {
						N++
					}
				}
			}
		}
	}
	return N
}

func partb(grid Grid) int {
	N := 0
	for i := range grid {
		for j := range grid[i] {
			if grid.At(i, j) == '#' {
				for k := j + 1; k < grid.Width(); k++ {
					for l := i; l < grid.Height(); l++ {
						di := l - i
						dj := k - j
						if grid.At(i+di, j+dj) == '#' && grid.At(i+dj, j-di) == '#' && grid.At(i+di+dj, j+dj-di) == '#' {
							N++
						}
					}
				}
			}
		}
	}
	return N
}

func solve(r io.Reader) (int, int) {
	sc := bufio.NewScanner(r)
	var grid Grid
	for sc.Scan() {
		grid = append(grid, bytes.Clone(sc.Bytes()))
	}
	chk(sc.Err())
	return parta(grid), partb(grid)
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
		wa, wb := 408, 2529
		if a != wa || b != wb {
			log.Fatalf("unexpected answers (%d, %d) != (%d, %d)", a, b, wa, wb)
		}
	}
}
