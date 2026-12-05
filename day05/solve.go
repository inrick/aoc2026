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

func eval(n int, b Button) int {
	switch b.op {
	case ButAppend:
		return n*10 + b.x
	case ButMul:
		return n * b.x
	case ButDiv:
		return n / b.x
	case ButReplace:
		digits := digitBase(n, 10)
		for i := range digits {
			if digits[i] == b.x {
				digits[i] = b.y
			}
		}
		return fromDigitBase(digits, 10)
	case ButOct:
		return fromDigitBase(digitBase(n, 8), 10)
	case ButBksp:
		return n / 10
	default:
		panic("unknown button")
	}
}

func digitBase(n, base int) []int {
	if n == 0 {
		return []int{0}
	}
	size := 1 + int(math.Floor(math.Log(float64(n))/math.Log(float64(base))))
	res := make([]int, size)
	for i := len(res); i > 0; i-- {
		res[i-1] = n % base
		n /= base
	}
	return res
}

func fromDigitBase(nn []int, base int) int {
	n, N := 0, 1
	for i := len(nn); i > 0; i-- {
		n += N * nn[i-1]
		N *= base
	}
	return n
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

func evalA(disp int, seen map[int]bool, depth int, buttons []Button) {
	seen[disp] = true
	if depth == 4 {
		return
	}
	for _, b := range buttons {
		evalA(eval(disp, b), seen, depth+1, buttons)
	}
}

func parta(buttons []Button) int {
	seen := make(map[int]bool)
	evalA(0, seen, 1, buttons)
	N := 0
	for k := range seen {
		N += k
	}
	return N
}

func evalB(disp int, seen map[int]bool, buttons []Button) {
	seen[disp] = true
	for _, b := range buttons {
		n := eval(disp, b)
		if n < 10000 && !seen[n] {
			evalB(n, seen, buttons)
		}
	}
}

func partb(buttons []Button) int {
	seen := make(map[int]bool)
	evalB(0, seen, buttons)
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
