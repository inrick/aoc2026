package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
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

type InstrKind int

const (
	KindAt InstrKind = iota
	KindRelative
	KindBetween
)

type Point struct{ x, y int }

func (p Point) Add(q Point) Point     { return Point{p.x + q.x, p.y + q.y} }
func (p Point) Between(q Point) Point { return Point{(p.x + q.x) / 2, (p.y + q.y) / 2} }

type Instruction struct {
	kind  InstrKind
	key   string
	fromA string
	fromB string
	Point
}

func parse(input string) Instruction {
	var instr Instruction
	ss := strings.Fields(input)
	instr.key = ss[0]
	switch ss[2] {
	case "at":
		instr.kind = KindAt
		must(fmt.Sscanf(ss[3], "%d,%d", &instr.x, &instr.y))
	case "between":
		instr.kind = KindBetween
		instr.fromA = ss[3]
		instr.fromB = ss[5]
	default:
		instr.kind = KindRelative
		must(fmt.Sscanf(ss[2], "%d,%d", &instr.x, &instr.y))
		instr.fromA = ss[4]
	}
	return instr
}

func resolve(t map[string]Instruction, res map[string]Point, key string) Point {
	if pt, ok := res[key]; ok {
		return pt
	}
	instr, ok := t[key]
	if !ok {
		panic(fmt.Sprintf("unknown key: %s", key))
	}
	switch instr.kind {
	case KindAt:
		res[key] = instr.Point
		return instr.Point
	case KindRelative:
		pt := instr.Point.Add(resolve(t, res, instr.fromA))
		res[key] = pt
		return pt
	case KindBetween:
		pt := resolve(t, res, instr.fromA).Between(resolve(t, res, instr.fromB))
		res[key] = pt
		return pt
	default:
		panic("unknown kind")
	}
}

func parta(input []Instruction) Point {
	t := make(map[string]Instruction)
	res := make(map[string]Point)
	for _, instr := range input {
		t[instr.key] = instr
	}
	return resolve(t, res, "SHOVEL")
}

func partb(input []Instruction) Point {
	return Point{}
}

func solve(r io.Reader) (Point, Point) {
	sc := bufio.NewScanner(r)
	var input []Instruction
	for sc.Scan() {
		input = append(input, parse(sc.Text()))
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
	log.Printf("a) %d,%d\n", a.x, a.y)
	log.Printf("b) %d,%d\n", b.x, b.y)

	// -102,-17 not the answer to b)

	//if *inputFile == "input" {
	//    wa, wb := Point{10827,17550}, Point{}
	//    if a != wa || b != wb {
	//        log.Fatalf("unexpected answers (%#v, %#v) != (%#v, %#v)", a, b, wa, wb)
	//    }
	//}
}
