package entities

import (
	"errors"
	"time"
)

const (
	gridSize       = 10
	commitmentSize = gridSize * gridSize
)

var (
	ErrCellOutOfGrid  = errors.New("cell out of the grid")
	ErrUnknownPlayer  = errors.New("unknown player")
	ErrAlreadyInMatch = errors.New("cannot reassign a player")
	ErrPlayYourself   = errors.New("cannot play against yourself")
)

type MatchedPlayer struct {
	playerID    string
	commitments []string
}

func NewMatchedPlayer(playerID string) *MatchedPlayer {
	return &MatchedPlayer{
		playerID:    playerID,
		commitments: make([]string, commitmentSize),
	}
}

func (mp *MatchedPlayer) IsPlayerReady() bool {
	if mp == nil {
		return false
	}

	for _, commitment := range mp.commitments {
		if commitment == "" {
			return false
		}
	}
	return len(mp.commitments) == commitmentSize
}

type Match struct {
	players      []*MatchedPlayer
	player1Turn  bool
	lastActivity time.Time
}

// CellIndex turns 1-based grid coordinates into a commitment index.
func CellIndex(x int, y int) (int, error) {
	if x < 1 || x > gridSize || y < 1 || y > gridSize {
		return 0, ErrCellOutOfGrid
	}
	return (x - 1) + (y-1)*gridSize, nil
}

func (m *Match) PlayerCommit(playerID string, commit string, index int) error {
	if index < 0 || index >= commitmentSize {
		return ErrCellOutOfGrid
	}

	for _, player := range m.players {
		if player != nil && player.playerID == playerID {
			player.commitments[index] = commit
			return nil
		}
	}

	return ErrUnknownPlayer
}

func (m *Match) IsPendingPlayer() bool {
	return m.players[1] == nil
}

func (m *Match) Player2Join(player2 string, now time.Time) error {
	if !m.IsPendingPlayer() {
		return ErrAlreadyInMatch
	}
	if m.players[0].playerID == player2 {
		return ErrPlayYourself
	}
	m.players[1] = NewMatchedPlayer(player2)
	m.lastActivity = now
	return nil
}

// NewPendingMatch opens a match waiting for a second player.
// player1Turn says who shoots first, drawn by the caller.
func NewPendingMatch(player1ID string, player1Turn bool, now time.Time) *Match {
	return &Match{
		players:      []*MatchedPlayer{NewMatchedPlayer(player1ID), nil},
		player1Turn:  player1Turn,
		lastActivity: now,
	}
}
