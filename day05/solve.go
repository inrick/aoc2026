package main

import (
	"bufio"
	"flag"
	"io"
	"log"
	"math"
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

type Display struct {
	val int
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
	x, y int
}

func (d *Display) eval(b Button) {
	switch b.op {
	case ButAppend:
		d.val *= 10
		d.val += b.x
	case ButMul:
		d.val *= b.x
	case ButDiv:
		d.val /= b.x
	case ButReplace:
		digits := digitBase(d.val, 10)
		for i := range digits {
			if digit(digits[i]) == b.x {
				digits[i] = byte(b.y) + '0'
			}
		}
		d.val = fromDigitBase(digits, 10)
	case ButOct:
		d.val = fromDigitBase(digitBase(d.val, 8), 10)
	case ButBksp:
		d.val /= 10
	default:
		panic("unknown button")
	}
}

func fromDigitBase(bb []byte, base int) int {
	n, N := 0, 1
	for i := len(bb); i > 0; i-- {
		n += N * digit(bb[i-1])
		N *= base
	}
	return n
}

func digitBase(n, base int) []byte {
	if n == 0 {
		return []byte{'0'}
	}
	size := 1 + int(math.Floor(math.Log(float64(n))/math.Log(float64(base))))
	res := make([]byte, size)
	for i := size; i > 0; i-- {
		res[i-1] = byte(n%base) + '0'
		n /= base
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
		b.x = digit(txt[1])
	case '/':
		b.op = ButDiv
		b.x = digit(txt[1])
	case 'o':
		b.op = ButOct
	case 'b':
		b.op = ButBksp
	default:
		if len(txt) == 4 {
			b.op = ButReplace
			b.x = digit(txt[0])
			b.y = digit(txt[3])
		} else {
			b.op = ButAppend
			b.x = digit(txt[0])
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
		pre := d.val
		d.eval(b)
		seen[d.val] = true
		evalA(d, seen, depth+1, buttons)
		d.val = pre
	}
}

func parta(buttons []Button) int {
	var d Display
	seen := make(map[int]bool)
	seen[0] = true
	evalA(&d, seen, 1, buttons)
	N := 0
	for k := range seen {
		N += k
	}
	return N
}

func evalB(d *Display, seen map[int]bool, buttons []Button) {
	for _, b := range buttons {
		pre := d.val
		d.eval(b)
		if len(digitBase(d.val, 10)) <= 4 && !seen[d.val] {
			seen[d.val] = true
			evalB(d, seen, buttons)
		}
		d.val = pre
	}
}

func partb(buttons []Button) int {
	var d Display
	seen := make(map[int]bool)
	seen[0] = true
	evalB(&d, seen, buttons)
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
