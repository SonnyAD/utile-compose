// Copyright 2013 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package entities

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

const (
	// A match with no activity for this long is dropped by Prune.
	matchIdleTimeout = time.Hour
)

var (
	ErrNotSignedIn         = errors.New("not signed in")
	ErrMatchNotFound       = errors.New("match not found")
	ErrNoOpponent          = errors.New("no opponent yet")
	ErrOpponentNotOnline   = errors.New("opponent not connected")
	ErrNoPendingMatchFound = errors.New("no pending match")
)

// Hub keeps the connected clients, the players and their matches.
//
// Every method takes the same lock: the hub is called from one goroutine per
// connection. Messages are queued on the client's buffered Send channel and
// never block; a client that cannot keep up is disconnected.
type Hub struct {
	mu sync.Mutex

	clients map[*Client]bool

	players map[string]*Player

	clientOf map[string]*Client

	matches map[string]*Match

	totalMatches    int
	finishedMatches int

	now func() time.Time
}

func NewHub() *Hub {
	return &Hub{
		clients:  make(map[*Client]bool),
		players:  make(map[string]*Player),
		clientOf: make(map[string]*Client),
		matches:  make(map[string]*Match),
		now:      time.Now,
	}
}

// Register adds a newly connected client.
func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[c] = true
	log.WithFields(log.Fields{"connectionsOpened": len(h.clients)}).Debug("New player connected")
}

// Unregister removes a client whose connection ended.
func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.dropLocked(c)
}

// dropLocked forgets a client and closes its Send channel, at most once.
func (h *Hub) dropLocked(c *Client) {
	if _, ok := h.clients[c]; !ok {
		return
	}

	delete(h.clients, c)
	close(c.Send)

	// The player may already have reconnected with another client.
	if h.clientOf[c.PlayerID] == c {
		delete(h.clientOf, c.PlayerID)

		if p, ok := h.players[c.PlayerID]; ok && !p.IsInMatch() {
			delete(h.players, c.PlayerID)
		}
	}
}

// sendLocked queues a message for a client without ever blocking.
func (h *Hub) sendLocked(c *Client, message []byte) {
	if _, ok := h.clients[c]; !ok {
		return
	}

	select {
	case c.Send <- message:
	default:
		log.WithFields(log.Fields{"player": c.PlayerID}).Warn("Send buffer full, dropping client")
		h.dropLocked(c)
	}
}

// sendToPlayerLocked queues a message for a player, if connected.
func (h *Hub) sendToPlayerLocked(playerID string, message []byte) {
	if c, ok := h.clientOf[playerID]; ok {
		h.sendLocked(c, message)
	}
}

// Reply queues a message for the client itself.
func (h *Hub) Reply(c *Client, message []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.sendLocked(c, message)
}

// SignIn attaches a player ID to a client.
func (h *Hub) SignIn(c *Client, playerID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[c]; !ok {
		return
	}

	if c.PlayerID != "" && c.PlayerID != playerID && h.clientOf[c.PlayerID] == c {
		delete(h.clientOf, c.PlayerID)
	}

	c.PlayerID = playerID

	if _, ok := h.players[playerID]; !ok {
		h.players[playerID] = NewPlayer(playerID)
	}

	h.clientOf[playerID] = c
}

// playerLocked returns the signed-in player behind a client.
func (h *Hub) playerLocked(c *Client) (*Player, error) {
	if c.PlayerID == "" || h.clientOf[c.PlayerID] != c {
		return nil, ErrNotSignedIn
	}

	p, ok := h.players[c.PlayerID]
	if !ok {
		return nil, ErrNotSignedIn
	}

	return p, nil
}

// currentMatchLocked returns the player and their match.
func (h *Hub) currentMatchLocked(c *Client) (*Player, *Match, error) {
	p, err := h.playerLocked(c)
	if err != nil {
		return nil, nil, err
	}

	m, ok := h.matches[p.CurrentMatchID]
	if !ok {
		return p, nil, ErrMatchNotFound
	}

	return p, m, nil
}

// SetNickname records the player's nickname.
func (h *Hub) SetNickname(c *Client, nickname string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	p, err := h.playerLocked(c)
	if err != nil {
		return err
	}

	p.SetNickname(nickname)
	return nil
}

// leaveMatchLocked takes a player out of their match, if any.
// A pending match is deleted: nobody else is in it.
func (h *Hub) leaveMatchLocked(p *Player) {
	if m, ok := h.matches[p.CurrentMatchID]; ok && m.IsPendingPlayer() {
		delete(h.matches, p.CurrentMatchID)
	}

	p.CurrentMatchID = ""
}

// NewMatch opens a pending match for the player and returns its ID.
func (h *Hub) NewMatch(c *Client) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	p, err := h.playerLocked(c)
	if err != nil {
		return "", err
	}

	h.leaveMatchLocked(p)

	matchID := uuid.NewString()
	h.matches[matchID] = NewPendingMatch(p.PlayerID, coinFlip(), h.now())
	h.totalMatches++
	p.CurrentMatchID = matchID

	return matchID, nil
}

// QuickMatch joins the player to any pending match.
func (h *Hub) QuickMatch(c *Client) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	p, err := h.playerLocked(c)
	if err != nil {
		return "", err
	}

	for matchID, m := range h.matches {
		if !m.IsPendingPlayer() || m.players[0].playerID == p.PlayerID {
			continue
		}

		if err := m.Player2Join(p.PlayerID, h.now()); err != nil {
			continue
		}

		h.leaveMatchLocked(p)
		p.CurrentMatchID = matchID

		h.sendToPlayerLocked(m.players[0].playerID, []byte("joined"))
		h.sendToPlayerLocked(m.players[1].playerID, []byte("youjoined"))

		return matchID, nil
	}

	return "", ErrNoPendingMatchFound
}

// opponentOf returns the other player of a match.
func opponentOf(m *Match, playerID string) (string, error) {
	if m.players[1] == nil {
		return "", ErrNoOpponent
	}

	if m.players[0].playerID == playerID {
		return m.players[1].playerID, nil
	}

	return m.players[0].playerID, nil
}

// MessageOpponent relays a message to the other player of the sender's match.
func (h *Hub) MessageOpponent(c *Client, message string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.messageOpponentLocked(c, message)
}

func (h *Hub) messageOpponentLocked(c *Client, message string) error {
	p, m, err := h.currentMatchLocked(c)
	if err != nil {
		return err
	}

	opponentID, err := opponentOf(m, p.PlayerID)
	if err != nil {
		return err
	}

	if _, ok := h.clientOf[opponentID]; !ok {
		return ErrOpponentNotOnline
	}

	m.lastActivity = h.now()
	h.sendToPlayerLocked(opponentID, []byte(message))

	return nil
}

// EndMatch ends the player's match and tells the opponent why.
// The player who ends the match loses it.
func (h *Hub) EndMatch(c *Client, reason string) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	p, m, err := h.currentMatchLocked(c)
	if err != nil {
		return err
	}

	if m.IsPendingPlayer() {
		h.leaveMatchLocked(p)
		return nil
	}

	matchID := p.CurrentMatchID

	if err := h.messageOpponentLocked(c, reason); err != nil {
		log.Debugf("EndMatch: %v", err)
	}

	for _, mp := range m.players {
		if player, ok := h.players[mp.playerID]; ok && player.CurrentMatchID == matchID {
			player.CurrentMatchID = ""
		}
	}

	delete(h.matches, matchID)
	h.finishedMatches++

	return nil
}

// PlayerCommit records a commitment and reports whether both fleets just became locked.
func (h *Hub) PlayerCommit(c *Client, commitment string, index int) (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	p, m, err := h.currentMatchLocked(c)
	if err != nil {
		return false, err
	}

	if m.IsPendingPlayer() {
		return false, ErrNoOpponent
	}

	wasReady := m.players[0].IsPlayerReady() && m.players[1].IsPlayerReady()

	if err := m.PlayerCommit(p.PlayerID, commitment, index); err != nil {
		return false, err
	}

	m.lastActivity = h.now()

	return !wasReady && m.players[0].IsPlayerReady() && m.players[1].IsPlayerReady(), nil
}

// StartBattle tells both players of the client's match that the battle starts.
func (h *Hub) StartBattle(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	_, m, err := h.currentMatchLocked(c)
	if err != nil || m.IsPendingPlayer() {
		return
	}

	for _, mp := range m.players {
		h.sendToPlayerLocked(mp.playerID, []byte("battlestart"))
	}
}

// FirstTurn gives the first turn to the player drawn when the match opened.
func (h *Hub) FirstTurn(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	_, m, err := h.currentMatchLocked(c)
	if err != nil || m.IsPendingPlayer() {
		return
	}

	if m.player1Turn {
		h.sendToPlayerLocked(m.players[0].playerID, []byte("turn"))
	} else {
		h.sendToPlayerLocked(m.players[1].playerID, []byte("turn"))
	}
}

// Prune drops matches idle for too long.
func (h *Hub) Prune() {
	h.mu.Lock()
	defer h.mu.Unlock()

	limit := h.now().Add(-matchIdleTimeout)

	for matchID, m := range h.matches {
		if m.lastActivity.After(limit) {
			continue
		}

		for _, mp := range m.players {
			if mp == nil {
				continue
			}

			p, ok := h.players[mp.playerID]
			if !ok || p.CurrentMatchID != matchID {
				continue
			}

			p.CurrentMatchID = ""

			if _, online := h.clientOf[p.PlayerID]; !online {
				delete(h.players, p.PlayerID)
			}
		}

		delete(h.matches, matchID)
	}
}

func (h *Hub) CountOnlinePlayers() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return len(h.clientOf)
}

func (h *Hub) CountTotalMatches() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.totalMatches
}

func (h *Hub) CountPendingMatches() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	count := 0
	for _, m := range h.matches {
		if m.IsPendingPlayer() {
			count++
		}
	}
	return count
}

func (h *Hub) CountOngoingMatches() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	count := 0
	for _, m := range h.matches {
		if !m.IsPendingPlayer() {
			count++
		}
	}
	return count
}

func (h *Hub) CountFinishedMatches() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.finishedMatches
}

// coinFlip returns a fair random boolean.
func coinFlip() bool {
	n, err := rand.Int(rand.Reader, big.NewInt(2))
	if err != nil {
		return false
	}
	return n.Int64() == 1
}
