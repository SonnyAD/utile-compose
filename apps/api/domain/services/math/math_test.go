package math

import (
	"bufio"
	"fmt"
	"math"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_CalculatePi(t *testing.T) {
	tt := map[string]struct {
		value    *big.Float
		expected string
	}{
		"pi": {
			value:    Chudnovsky(10000),
			expected: fmt.Sprint(math.Pi),
		},
		"tau": {
			value:    ChudnovskyTau(10000),
			expected: fmt.Sprint(math.Pi * 2.0),
		},
	}

	for name, tc := range tt {
		t.Run(name, func(t *testing.T) {
			strVal := fmt.Sprintf("%.1000000f", tc.value)

			f, err := os.Create("/tmp/" + name)
			assert.NoError(t, err)

			defer f.Close()

			w := bufio.NewWriter(f)
			_, err = w.WriteString(strVal)
			assert.NoError(t, err)

			assert.True(t, strings.HasPrefix(strVal, tc.expected))
		})
	}
}

func Benchmark_CalculatePi(b *testing.B) {
	tt := map[string]struct {
		value int
	}{
		"10": {
			value: 10,
		},
		"100": {
			value: 100,
		},
		"1000": {
			value: 1000,
		},
		"10000": {
			value: 10000,
		},
		"100000": {
			value: 100000,
		},
		"1000000": {
			value: 1000000,
		},
	}

	for name, tc := range tt {
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				Chudnovsky(tc.value)
			}
		})
	}
}

func Test_ReadNextPage(t *testing.T) {
	AssetsDir = "../../../assets"

	first := ReadNextPage("pi", 0, 10)
	assert.Equal(t, "3.14159265", string(first))
	assert.Equal(t, "6.28318530", string(ReadNextPage("tau", 0, 10)))

	// The file holds 1000002 bytes, so page 100000 of 10 has the last 2 bytes only.
	assert.Len(t, ReadNextPage("pi", 100000, 10), 2)
	assert.Nil(t, ReadNextPage("pi", 100001, 10))

	tt := map[string]struct {
		constant string
		page     int
		pageSize int
	}{
		"unknown constant":    {"e", 0, 10},
		"path in constant":    {"../go.mod", 0, 10},
		"negative page":       {"pi", -1, 10},
		"empty page":          {"pi", 0, 0},
		"page size too big":   {"pi", 0, MaxPageSize + 1},
		"huge page size":      {"pi", 0, 99999999999},
		"offset past the end": {"pi", 1 << 40, MaxPageSize},
	}
	for name, tc := range tt {
		t.Run(name, func(t *testing.T) {
			assert.Nil(t, ReadNextPage(tc.constant, tc.page, tc.pageSize))
		})
	}
}
