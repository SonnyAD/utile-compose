package math

import (
	"errors"
	"io"
	"math/big"
	"os"
	"path/filepath"
)

/*
The following code is somehow a direct translation of the Python code provided on the wikipedia page below:
https://en.wikipedia.org/wiki/Chudnovsky_algorithm#Python_code
*/
const floatPrecision uint = 100000 // 100K

func newBigFloat(v float64) *big.Float {
	return big.NewFloat(v).SetPrec(floatPrecision)
}

func binarySplit(a int, b int) (*big.Float, *big.Float, *big.Float) {
	var Pab, Qab, Rab *big.Float

	if b == a+1 {
		A := newBigFloat(float64(a))
		o := newBigFloat(1)
		i := newBigFloat(10939058860032000)
		j := newBigFloat(545140134)
		k := newBigFloat(13591409)
		e := newBigFloat(0).Set(o.Add(o.Mul(newBigFloat(6), A), newBigFloat(-5)))
		f := newBigFloat(0).Set(o.Add(o.Mul(newBigFloat(2), A), newBigFloat(-1)))
		g := newBigFloat(0).Set(o.Add(o.Mul(newBigFloat(6), A), newBigFloat(-1)))

		Pab = newBigFloat(-1)
		Pab.Mul(Pab, e)
		Pab.Mul(Pab, f)
		Pab.Mul(Pab, g)

		Qab = i.Mul(i, cube(A))

		Rab = newBigFloat(1)
		Rab.Mul(Rab, Pab)

		j.Mul(j, A)
		j.Add(j, k)
		Rab.Mul(Rab, j)
	} else {
		m := (a + b) / 2
		Pam, Qam, Ram := binarySplit(a, m)
		Pmb, Qmb, Rmb := binarySplit(m, b)

		o1 := newBigFloat(1)
		o2 := newBigFloat(1)
		o3 := newBigFloat(1)
		o4 := newBigFloat(1)

		Pab = o1.Mul(Pam, Pmb)
		Qab = o2.Mul(Qam, Qmb)

		o3.Mul(Qmb, Ram)
		o4.Mul(Pam, Rmb)
		Rab = o3.Add(o3, o4)
	}
	return Pab, Qab, Rab
}

func cube(v *big.Float) *big.Float {
	result := newBigFloat(1)
	result.Mul(result, v)
	result.Mul(result, v)
	result.Mul(result, v)
	return result
}

// chudnovsky computes π using the Chudnovsky algorithm
func Chudnovsky(n int) *big.Float {
	_, Q1n, R1n := binarySplit(1, n)
	k := newBigFloat(426880.0)
	l := newBigFloat(1).Sqrt(newBigFloat(10005.0))
	m := newBigFloat(13591409.0)

	deno := newBigFloat(1).Mul(newBigFloat(1).Mul(k, l), Q1n)
	divi := newBigFloat(1).Add(newBigFloat(1).Mul(m, Q1n), R1n)

	return newBigFloat(1).Quo(deno, divi)
}

func ChudnovskyTau(n int) *big.Float {
	pi := Chudnovsky(n)
	pi.Mul(pi, newBigFloat(2.0))

	return pi
}

// AssetsDir holds the pi and tau files, one digit per byte after "3." or "6.".
var AssetsDir = "./assets"

// MaxPageSize bounds the page a client can ask for. The front asks for 1000.
const MaxPageSize = 10000

// ReadNextPage returns the given page of the pi or tau file, or nil when the
// constant is unknown, the page is out of range or the file cannot be read.
// The last page can be shorter than pageSize.
func ReadNextPage(constant string, page int, pageSize int) []byte {
	// The file name comes from a literal, never from the client's input.
	var name string
	switch constant {
	case "pi":
		name = "pi"
	case "tau":
		name = "tau"
	default:
		return nil
	}
	if page < 0 || pageSize <= 0 || pageSize > MaxPageSize {
		return nil
	}

	f, err := os.Open(filepath.Join(AssetsDir, name))
	if err != nil {
		return nil
	}
	defer f.Close()

	buffer := make([]byte, pageSize)
	n, err := f.ReadAt(buffer, int64(page)*int64(pageSize))
	if err != nil && !errors.Is(err, io.EOF) {
		return nil
	}
	if n == 0 {
		return nil
	}

	return buffer[:n]
}
