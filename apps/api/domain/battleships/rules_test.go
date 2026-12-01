package battleships

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The browser computes the same value with crypto.subtle.digest.
func Test_Commitment(t *testing.T) {
	t.Parallel()

	salt := "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"
	// Computed independently: sha256("3:" + salt).
	assert.Equal(t, "7cfff1e5d1e0f21fa44be98f35a90c606186d4632ab8c09154db17114bf16bf1", Commitment(3, salt))
	assert.True(t, Opens(Commitment(3, salt), 3, salt))
	assert.False(t, Opens(Commitment(3, salt), 0, salt))
	assert.False(t, Opens(Commitment(3, salt), 3, "00"))
	assert.False(t, Opens(Commitment(9, salt), 9, salt), "9 is not a ship id")
}

// fleet places the five ships at the given 1-based starts.
func fleet(t *testing.T, placements map[int][3]int) []int {
	t.Helper()
	board := make([]int, CellCount)
	for id, p := range placements {
		x, y, vertical := p[0], p[1], p[2] == 1
		for k := range shipLengths[id] {
			cx, cy := x, y
			if vertical {
				cy += k
			} else {
				cx += k
			}
			i, ok := CellIndex(cx, cy)
			if !ok {
				t.Fatalf("ship %d leaves the grid", id)
			}
			board[i] = id
		}
	}
	return board
}

func standardFleet(t *testing.T) []int {
	return fleet(t, map[int][3]int{1: {1, 1, 0}, 2: {1, 3, 0}, 3: {1, 5, 0}, 4: {1, 7, 0}, 5: {1, 9, 0}})
}

func Test_LegalFleet(t *testing.T) {
	t.Parallel()

	assert.True(t, LegalFleet(standardFleet(t)))
	assert.True(t, LegalFleet(fleet(t, map[int][3]int{1: {10, 1, 1}, 2: {9, 1, 1}, 3: {1, 10, 0}, 4: {4, 10, 0}, 5: {7, 10, 0}})), "vertical and touching ships")

	missing := standardFleet(t)
	missing[0] = 0
	assert.False(t, LegalFleet(missing), "carrier one cell short")

	extra := standardFleet(t)
	extra[99] = 5
	assert.False(t, LegalFleet(extra), "patrol with three cells")

	bent := standardFleet(t)
	bent[4] = 0  // carrier (5,1)
	bent[10] = 1 // carrier (1,2)
	assert.False(t, LegalFleet(bent), "bent carrier")

	// A horizontal ship cannot wrap onto the next row.
	wrapped := make([]int, CellCount)
	copy(wrapped, standardFleet(t))
	for i := range wrapped {
		if wrapped[i] == 5 {
			wrapped[i] = 0
		}
	}
	wrapped[29], wrapped[30] = 5, 5 // (10,3) and (1,4) are consecutive indexes
	assert.False(t, LegalFleet(wrapped), "patrol wrapping from x=10 to x=1")

	noFleet := make([]int, CellCount)
	assert.False(t, LegalFleet(noFleet))

	assert.False(t, LegalFleet(standardFleet(t)[:99]))

	invalid := standardFleet(t)
	invalid[99] = 7
	assert.False(t, LegalFleet(invalid))
}
