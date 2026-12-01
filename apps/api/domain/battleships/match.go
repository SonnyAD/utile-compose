package battleships

import "time"

type Phase string

const (
	PhaseWaiting Phase = "waiting"
	PhasePlacing Phase = "placing"
	PhaseBattle  Phase = "battle"
	PhaseReveal  Phase = "reveal"
)

// Reasons sent in "over".
const (
	ReasonSunk     = "sunk"
	ReasonCheating = "cheating"
	ReasonTimeout  = "timeout"
	ReasonForfeit  = "forfeit"
	ReasonGaveUp   = "gaveup"
)

// Shot is one resolved shot.
type Shot struct {
	shooter int
	x, y    int
	hit     bool
	sunk    string
}

// seat is one player's side of a match.
type seat struct {
	playerID string

	// The 100 commitments, nil until sent.
	commitments []string

	// Cell values opened by shots on this seat's board, -1 when not shot.
	opened []int

	// Cells of this seat's fleet that were hit.
	hitsTaken int

	// Cells this seat has shot at.
	shotsFired map[int]bool

	// The whole board, after a checked reveal.
	board    []int
	revealed bool
	legal    bool

	// Zero while connected.
	offlineSince time.Time
}

func newSeat(playerID string) *seat {
	opened := make([]int, CellCount)
	for i := range opened {
		opened[i] = -1
	}
	return &seat{playerID: playerID, opened: opened, shotsFired: map[int]bool{}}
}

// pendingShot waits for the defender's "open".
type pendingShot struct {
	x, y     int
	index    int
	deadline time.Time
}

type Match struct {
	id      string
	private bool
	phase   Phase
	seats   [2]*seat

	// Index of the seat whose turn it is.
	turn int

	pending *pendingShot
	shots   []Shot

	revealDeadline time.Time
	lastActivity   time.Time
}

func newMatch(id string, private bool, owner string, now time.Time) *Match {
	return &Match{
		id:           id,
		private:      private,
		phase:        PhaseWaiting,
		seats:        [2]*seat{newSeat(owner), nil},
		lastActivity: now,
	}
}

// seatOf returns the seat index of a player, or -1.
func (m *Match) seatOf(playerID string) int {
	for i, s := range m.seats {
		if s != nil && s.playerID == playerID {
			return i
		}
	}
	return -1
}

// sunkShip reports the ship sunk by the last hit on a seat, if any.
func (s *seat) sunkShip(value int) string {
	if value == 0 {
		return ""
	}

	count := 0
	for _, v := range s.opened {
		if v == value {
			count++
		}
	}

	if count == shipLengths[value] {
		return shipNames[value]
	}
	return ""
}
