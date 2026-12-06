package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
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

func appendIfMissing(arr []int, x int) []int {
	if slices.Contains(arr, x) {
		return arr
	}
	return append(arr, x)
}

type node struct {
	id, dist int
}

func bfs(conns Conns, visit0 int) int {
	visit := node{id: visit0, dist: 0}
	seen := make(map[int]bool)
	seen[visit0] = true
	res := 0
	var q []node
	for {
		res ^= visit.dist
		for _, n := range conns[visit.id] {
			if !seen[n] {
				q = append(q, node{id: n, dist: visit.dist + 1})
				seen[n] = true
			}
		}
		if len(q) == 0 {
			break
		}
		visit = q[0]
		q = q[1:]
	}
	return res
}

func parta(conns Conns) int {
	N := -1
	for id := range conns {
		if res := bfs(conns, id); res == 0 {
			if N != -1 {
				panic("invariant does not hold")
			}
			N = id
		}
	}
	return N
}

type Coord struct{ x, y int }

func partb(conns Conns) int {
	coords := make([]Coord, len(conns))
	//coords[0] = Coord{47, 30}
	//coords[1] = Coord{29, 59}
	//coords[2] = Coord{56, 35}

	// example
	coords[0] = Coord{11, 20}
	coords[1] = Coord{10, 22}
	coords[2] = Coord{12, 20}

	N := 0
	return N
}

type Conns map[int][]int

func solve(r io.Reader) (int, int) {
	sc := bufio.NewScanner(r)
	input := make(Conns)
	for sc.Scan() {
		from, to, _ := strings.Cut(sc.Text(), "-")
		var target []int
		for id := range strings.SplitSeq(to, ",") {
			target = append(target, must(strconv.Atoi(id)))
		}
		fromId := must(strconv.Atoi(from))
		input[fromId] = append(input[fromId], target...)
	}
	chk(sc.Err())

	sat := make(Conns)
	for k, v := range input {
		for _, w := range v {
			sat[k] = appendIfMissing(sat[k], w)
			sat[w] = appendIfMissing(sat[w], k)
		}
	}

	return parta(sat), partb(sat)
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

	//if *inputFile == "input" {
	//    wa, wb := 1582, 0
	//    if a != wa || b != wb {
	//        log.Fatalf("unexpected answers (%d, %d) != (%d, %d)", a, b, wa, wb)
	//    }
	//}
}
