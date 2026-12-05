package main

import (
	"bufio"
	"bytes"
	"flag"
	"io"
	"log"
	"math"
	"os"
	"strconv"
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

type Display struct {
	val []byte
}

type ButOp int

const (
	ButAppend ButOp = iota
	ButMul
	ButDiv
	ButReplace
	ButOct
	ButBksp
)

type Button struct {
	op   ButOp
	x, y byte
}

func NewDisplay() *Display {
	return &Display{val: []byte{'0'}}
}

func (d *Display) num() int {
	n, N := 0, 1
	for i := len(d.val); i > 0; i-- {
		n += N * digit(d.val[i-1])
		N *= 10
	}
	return n
}

func (d *Display) set(n int) {
	s := strconv.Itoa(n)
	d.val = []byte(s)
}

func (d *Display) eval(b Button) {
	switch b.op {
	case ButAppend:
		if len(d.val) == 1 && d.val[0] == '0' {
			d.val[0] = b.x
		} else {
			d.val = append(d.val, b.x)
		}
	case ButMul:
		d.set(d.num() * digit(b.x))
	case ButDiv:
		d.set(d.num() / digit(b.x))
	case ButReplace:
		for i := range d.val {
			if d.val[i] == b.x {
				d.val[i] = b.y
			}
		}
	case ButOct:
		d.val = oct(d.num())
	case ButBksp:
		if len(d.val) == 1 {
			d.val = []byte{'0'}
		} else {
			d.val = d.val[:len(d.val)-1]
		}
	default:
		panic("unknown button")
	}
}

func oct(n int) []byte {
	if n == 0 {
		return []byte{'0'}
	}
	size := 1 + int(math.Floor(math.Log(float64(n))/math.Log(float64(8))))
	res := make([]byte, size)
	for i := size; i > 0; i-- {
		res[i-1] = byte(n%8) + '0'
		n /= 8
	}
	return res
}

func parse(s string) Button {
	var b Button
	if len(s) < 3 || s[0] != '[' || s[len(s)-1] != ']' {
		panic("invalid input")
	}
	txt := s[1 : len(s)-1]
	switch txt[0] {
	case '*':
		b.op = ButMul
		b.x = txt[1]
	case '/':
		b.op = ButDiv
		b.x = txt[1]
	case 'o':
		b.op = ButOct
	case 'b':
		b.op = ButBksp
	default:
		if len(txt) == 4 {
			b.op = ButReplace
			b.x = txt[0]
			b.y = txt[3]
		} else {
			b.op = ButAppend
			b.x = txt[0]
		}
	}
	return b
}

func digit(c byte) int { return int(c - '0') }

func evalA(d *Display, seen map[int]bool, depth int, buttons []Button) {
	if depth == 4 {
		return
	}
	for _, b := range buttons {
		pre := bytes.Clone(d.val)
		d.eval(b)
		seen[d.num()] = true
		evalA(d, seen, depth+1, buttons)
		d.val = pre
	}
}

func parta(buttons []Button) int {
	d := NewDisplay()
	seen := make(map[int]bool)
	seen[0] = true
	evalA(d, seen, 1, buttons)
	N := 0
	for k := range seen {
		N += k
	}
	return N
}

func evalB(d *Display, seen map[int]bool, buttons []Button) {
	for _, b := range buttons {
		pre := bytes.Clone(d.val)
		d.eval(b)
		n := d.num()
		if len(d.val) <= 4 && !seen[n] {
			seen[n] = true
			evalB(d, seen, buttons)
		}
		d.val = pre
	}
}

func partb(buttons []Button) int {
	d := NewDisplay()
	seen := make(map[int]bool)
	seen[0] = true
	evalB(d, seen, buttons)
	N := 0
	for k := range seen {
		N += k
	}
	return N
}

func solve(r io.Reader) (int, int) {
	sc := bufio.NewScanner(r)
	sc.Split(bufio.ScanWords)
	var input []Button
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
	log.Printf("a) %d\n", a)
	log.Printf("b) %d\n", b)

	if *inputFile == "input" {
		wa, wb := 21660, 41762945
		if a != wa || b != wb {
			log.Fatalf("unexpected answers (%d, %d) != (%d, %d)", a, b, wa, wb)
		}
	}
}
