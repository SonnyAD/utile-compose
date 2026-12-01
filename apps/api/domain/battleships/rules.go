// Package battleships referees Battleships matches between two browsers.
//
// The protocol is described in docs/battleships-protocol.md at the root of the
// repository.
package battleships

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
)

const (
	GridSize  = 10
	CellCount = GridSize * GridSize
	FleetSize = 17
)

// Ship ids are the cell values: 0 is water.
var shipLengths = map[int]int{1: 5, 2: 4, 3: 3, 4: 3, 5: 2}

var shipNames = map[int]string{1: "carrier", 2: "battleship", 3: "destroyer", 4: "submarine", 5: "patrol"}

var (
	hexPattern      = regexp.MustCompile(`^[0-9a-f]{64}$`)
	playerIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// Commitment is what the browser sends for a cell before the battle.
func Commitment(value int, salt string) string {
	sum := sha256.Sum256([]byte(strconv.Itoa(value) + ":" + salt))
	return hex.EncodeToString(sum[:])
}

func validValue(value int) bool {
	return value >= 0 && value <= len(shipLengths)
}

// Opens reports whether value and salt open the commitment.
func Opens(commitment string, value int, salt string) bool {
	return validValue(value) && hexPattern.MatchString(salt) && Commitment(value, salt) == commitment
}

// CellIndex turns 1-based coordinates into an index in the board.
func CellIndex(x int, y int) (int, bool) {
	if x < 1 || x > GridSize || y < 1 || y > GridSize {
		return 0, false
	}
	return (x - 1) + (y-1)*GridSize, true
}

// LegalFleet reports whether a board holds exactly the five ships, each in a
// straight unbroken line of its length. Ships may touch, but a cell holds one
// value, so they cannot overlap.
func LegalFleet(board []int) bool {
	if len(board) != CellCount {
		return false
	}

	cells := map[int][]int{}
	for i, v := range board {
		if !validValue(v) {
			return false
		}
		if v != 0 {
			cells[v] = append(cells[v], i)
		}
	}

	for id, length := range shipLengths {
		c := cells[id]
		if len(c) != length {
			return false
		}

		// Indexes come in increasing order: a horizontal ship steps by 1 on one
		// row, a vertical one steps by GridSize.
		step := 1
		if length > 1 && c[1]-c[0] == GridSize {
			step = GridSize
		}

		for k := 1; k < length; k++ {
			if c[k]-c[k-1] != step {
				return false
			}
		}

		if step == 1 && c[0]/GridSize != c[length-1]/GridSize {
			return false
		}
	}

	return true
}
