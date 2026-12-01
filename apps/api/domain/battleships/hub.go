package battleships

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"sync"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

const (
	// Time to answer "incoming" or "reveal", and to come back after a disconnection.
	answerTimeout = 30 * time.Second
	offlineLimit  = 30 * time.Second

	// A match with no activity for this long is deleted.
	idleTimeout = time.Hour
)

var allowedEmojis = map[string]bool{"😜": true, "🫡": true, "😵": true, "🤯": true, "🫣": true, "🛟": true}

// Error codes sent in {"t":"error"}.
var (
	ErrBadMessage    = errors.New("bad_message")
	ErrBadPlayer     = errors.New("bad_player")
	ErrNotSignedIn   = errors.New("not_signed_in")
	ErrInMatch       = errors.New("in_match")
	ErrNoMatch       = errors.New("no_match")
	ErrMatchNotFound = errors.New("match_not_found")
	ErrOwnMatch      = errors.New("own_match")
	ErrNoPublicMatch = errors.New("no_public_match")
	ErrWrongPhase    = errors.New("wrong_phase")
	ErrBadCommit     = errors.New("bad_commit")
	ErrNotYourTurn   = errors.New("not_your_turn")
	ErrBadCell       = errors.New("bad_cell")
	ErrAlreadyShot   = errors.New("already_shot")
	ErrUnexpected    = errors.New("unexpected_open")
	ErrBadReveal     = errors.New("bad_reveal")
	ErrBadEmoji      = errors.New("bad_emoji")
	ErrReplaced      = errors.New("replaced")
)

type msg map[string]any

// inbound is any message from a browser; each type uses some of the fields.
type inbound struct {
	T       string          `json:"t"`
	Player  string          `json:"player"`
	Private bool            `json:"private"`
	Match   string          `json:"match"`
	Cells   json.RawMessage `json:"cells"`
	X       int             `json:"x"`
	Y       int             `json:"y"`
	Value   *int            `json:"value"`
	Salt    string          `json:"salt"`
	Emoji   string          `json:"emoji"`
}

type opening struct {
	Value *int   `json:"value"`
	Salt  string `json:"salt"`
}

// Hub holds the connections and matches, and referees them.
//
// One lock covers everything: the hub is called from one goroutine per
// connection and from the ticker. Sending never blocks; a client that cannot
// keep up is disconnected.
type Hub struct {
	mu sync.Mutex

	clients  map[*Client]bool
	clientOf map[string]*Client
	matchOf  map[string]string
	matches  map[string]*Match

	totalMatches    int
	finishedMatches int

	now   func() time.Time
	newID func() string
	coin  func() bool
}

func NewHub() *Hub {
	return &Hub{
		clients:  map[*Client]bool{},
		clientOf: map[string]*Client{},
		matchOf:  map[string]string{},
		matches:  map[string]*Match{},
		now:      time.Now,
		newID:    uuid.NewString,
		coin:     coinFlip,
	}
}

func coinFlip() bool {
	n, err := rand.Int(rand.Reader, big.NewInt(2))
	return err == nil && n.Int64() == 1
}

// Register adds a new connection.
func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[c] = true
}

// Unregister removes a closed connection. A player in a match has
// offlineLimit to come back.
func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.dropLocked(c)
}

func (h *Hub) dropLocked(c *Client) {
	if !h.clients[c] {
		return
	}

	delete(h.clients, c)
	close(c.Send)

	if c.playerID == "" || h.clientOf[c.playerID] != c {
		return
	}

	delete(h.clientOf, c.playerID)

	if m, i := h.matchOfLocked(c.playerID); m != nil {
		m.seats[i].offlineSince = h.now()
		h.sendSeatLocked(m, 1-i, msg{"t": "opponent", "status": "offline"})
	}
}

func (h *Hub) sendLocked(c *Client, m msg) {
	if !h.clients[c] {
		return
	}

	data, err := json.Marshal(m)
	if err != nil {
		log.Warnf("battleships: cannot encode %v: %v", m["t"], err)
		return
	}

	select {
	case c.Send <- data:
	default:
		log.Warn("battleships: send buffer full, dropping client")
		h.dropLocked(c)
	}
}

func (h *Hub) sendPlayerLocked(playerID string, m msg) {
	if c, ok := h.clientOf[playerID]; ok {
		h.sendLocked(c, m)
	}
}

func (h *Hub) sendSeatLocked(m *Match, i int, message msg) {
	if i >= 0 && i < 2 && m.seats[i] != nil {
		h.sendPlayerLocked(m.seats[i].playerID, message)
	}
}

func (h *Hub) matchOfLocked(playerID string) (*Match, int) {
	m, ok := h.matches[h.matchOf[playerID]]
	if !ok {
		return nil, -1
	}
	return m, m.seatOf(playerID)
}

// Handle runs one message from a browser. A refused message gets an
// {"t":"error"} answer and changes nothing.
func (h *Hub) Handle(c *Client, data []byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	err := h.handleLocked(c, data)
	if err != nil {
		h.sendLocked(c, msg{"t": "error", "code": err.Error()})
	}
	return err
}

//nolint:gocyclo
func (h *Hub) handleLocked(c *Client, data []byte) error {
	var in inbound
	if err := json.Unmarshal(data, &in); err != nil {
		return ErrBadMessage
	}

	if in.T == "hello" {
		return h.helloLocked(c, in.Player)
	}

	if c.playerID == "" || h.clientOf[c.playerID] != c {
		return ErrNotSignedIn
	}

	player := c.playerID
	m, i := h.matchOfLocked(player)
	if m != nil {
		m.lastActivity = h.now()
	}

	switch in.T {
	case "create":
		return h.createLocked(c, m, in.Private)
	case "join":
		return h.joinLocked(player, m, in.Match)
	case "leave":
		if m == nil {
			return nil
		}
		if m.phase != PhaseWaiting {
			return ErrInMatch
		}
		h.deleteMatchLocked(m)
		return nil
	case "giveup":
		if m == nil {
			return ErrNoMatch
		}
		if m.phase == PhaseWaiting {
			h.deleteMatchLocked(m)
			return nil
		}
		h.endLocked(m, 1-i, ReasonGaveUp)
		return nil
	case "emoji":
		if m == nil || m.seats[1] == nil {
			return ErrNoMatch
		}
		if !allowedEmojis[in.Emoji] {
			return ErrBadEmoji
		}
		h.sendSeatLocked(m, 1-i, msg{"t": "emoji", "emoji": in.Emoji})
		return nil
	case "commit":
		return h.commitLocked(m, i, in.Cells)
	case "shoot":
		return h.shootLocked(m, i, in.X, in.Y)
	case "open":
		return h.openLocked(m, i, in)
	case "reveal":
		return h.revealLocked(m, i, in.Cells)
	}

	return ErrBadMessage
}

func (h *Hub) helloLocked(c *Client, player string) error {
	if !playerIDPattern.MatchString(player) {
		return ErrBadPlayer
	}

	if c.playerID != "" && c.playerID != player && h.clientOf[c.playerID] == c {
		delete(h.clientOf, c.playerID)
	}

	// The same player in another tab: the newest connection wins.
	if old, ok := h.clientOf[player]; ok && old != c {
		h.sendLocked(old, msg{"t": "error", "code": ErrReplaced.Error()})
	}

	c.playerID = player
	h.clientOf[player] = c

	m, i := h.matchOfLocked(player)
	if m == nil {
		h.sendLocked(c, msg{"t": "welcome", "match": nil})
		return nil
	}

	s := m.seats[i]
	if !s.offlineSince.IsZero() {
		s.offlineSince = time.Time{}
		h.sendSeatLocked(m, 1-i, msg{"t": "opponent", "status": "online"})
	}

	h.sendLocked(c, msg{"t": "welcome", "match": h.stateLocked(m, i)})

	// Questions asked while this player was away.
	if m.phase == PhaseBattle && m.pending != nil && m.turn == 1-i {
		h.sendLocked(c, msg{"t": "incoming", "x": m.pending.x, "y": m.pending.y})
	}
	if m.phase == PhaseReveal && !s.revealed {
		h.sendLocked(c, msg{"t": "reveal"})
	}

	return nil
}

func (h *Hub) stateLocked(m *Match, i int) msg {
	opponent := m.seats[1-i]

	shots := make([]msg, 0, len(m.shots))
	for _, s := range m.shots {
		shots = append(shots, h.shotMsg(s, i))
	}

	return msg{
		"id":                m.id,
		"private":           m.private,
		"phase":             m.phase,
		"opponentOnline":    opponent != nil && h.isOnlineLocked(opponent),
		"yourTurn":          m.phase == PhaseBattle && m.turn == i && m.pending == nil,
		"youCommitted":      m.seats[i].commitments != nil,
		"opponentCommitted": opponent != nil && opponent.commitments != nil,
		"shots":             shots,
	}
}

func (h *Hub) shotMsg(s Shot, viewer int) msg {
	shooter := "opponent"
	if s.shooter == viewer {
		shooter = "you"
	}

	var sunk any
	if s.sunk != "" {
		sunk = s.sunk
	}

	return msg{"shooter": shooter, "x": s.x, "y": s.y, "hit": s.hit, "sunk": sunk}
}

func (h *Hub) isOnlineLocked(s *seat) bool {
	_, ok := h.clientOf[s.playerID]
	return ok && s.offlineSince.IsZero()
}

func (h *Hub) createLocked(c *Client, m *Match, private bool) error {
	if m != nil {
		if m.phase != PhaseWaiting {
			return ErrInMatch
		}
		h.deleteMatchLocked(m)
	}

	id := h.newID()
	h.matches[id] = newMatch(id, private, c.playerID, h.now())
	h.matchOf[c.playerID] = id
	h.totalMatches++

	h.sendLocked(c, msg{"t": "created", "match": id, "private": private})
	return nil
}

func (h *Hub) joinLocked(player string, current *Match, matchID string) error {
	if current != nil && current.phase != PhaseWaiting {
		return ErrInMatch
	}

	var target *Match

	if matchID != "" {
		m, ok := h.matches[matchID]
		if !ok || m.phase != PhaseWaiting {
			return ErrMatchNotFound
		}
		if m.seats[0].playerID == player {
			return ErrOwnMatch
		}
		target = m
	} else {
		// The public match waiting the longest, with its owner online.
		for _, m := range h.matches {
			if m.phase != PhaseWaiting || m.private || m.seats[0].playerID == player || !h.isOnlineLocked(m.seats[0]) {
				continue
			}
			if target == nil || m.lastActivity.Before(target.lastActivity) {
				target = m
			}
		}
		if target == nil {
			return ErrNoPublicMatch
		}
	}

	if current != nil {
		h.deleteMatchLocked(current)
	}

	target.seats[1] = newSeat(player)
	target.phase = PhasePlacing
	target.lastActivity = h.now()
	h.matchOf[player] = target.id

	joined := msg{"t": "opponent", "status": "joined", "match": target.id}
	h.sendSeatLocked(target, 0, joined)
	h.sendSeatLocked(target, 1, joined)

	return nil
}

func (h *Hub) commitLocked(m *Match, i int, raw json.RawMessage) error {
	if m == nil {
		return ErrNoMatch
	}
	if m.phase != PhasePlacing || m.seats[i].commitments != nil {
		return ErrWrongPhase
	}

	var cells []string
	if err := json.Unmarshal(raw, &cells); err != nil || len(cells) != CellCount {
		return ErrBadCommit
	}
	for _, cell := range cells {
		if !hexPattern.MatchString(cell) {
			return ErrBadCommit
		}
	}

	m.seats[i].commitments = cells
	h.sendSeatLocked(m, 1-i, msg{"t": "opponent", "status": "ready"})

	if m.seats[1-i].commitments == nil {
		return nil
	}

	m.phase = PhaseBattle
	m.turn = 0
	if h.coin() {
		m.turn = 1
	}

	for s := range 2 {
		h.sendSeatLocked(m, s, msg{"t": "battle", "yourTurn": m.turn == s})
	}

	return nil
}

func (h *Hub) shootLocked(m *Match, i int, x int, y int) error {
	if m == nil {
		return ErrNoMatch
	}
	if m.phase != PhaseBattle {
		return ErrWrongPhase
	}
	if m.turn != i || m.pending != nil {
		return ErrNotYourTurn
	}

	index, ok := CellIndex(x, y)
	if !ok {
		return ErrBadCell
	}
	if m.seats[i].shotsFired[index] {
		return ErrAlreadyShot
	}

	m.seats[i].shotsFired[index] = true
	m.pending = &pendingShot{x: x, y: y, index: index, deadline: h.now().Add(answerTimeout)}

	h.sendSeatLocked(m, 1-i, msg{"t": "incoming", "x": x, "y": y})
	return nil
}

func (h *Hub) openLocked(m *Match, i int, in inbound) error {
	if m == nil {
		return ErrNoMatch
	}
	if m.phase != PhaseBattle || m.pending == nil || m.turn != 1-i || m.pending.x != in.X || m.pending.y != in.Y {
		return ErrUnexpected
	}
	if in.Value == nil {
		return ErrBadMessage
	}

	defender := m.seats[i]
	shooter := 1 - i
	index := m.pending.index

	if !Opens(defender.commitments[index], *in.Value, in.Salt) {
		h.endLocked(m, shooter, ReasonCheating)
		return nil
	}

	value := *in.Value
	defender.opened[index] = value

	shot := Shot{shooter: shooter, x: in.X, y: in.Y, hit: value != 0}
	if shot.hit {
		defender.hitsTaken++
		shot.sunk = defender.sunkShip(value)
	}

	m.shots = append(m.shots, shot)
	m.pending = nil

	for s := range 2 {
		result := h.shotMsg(shot, s)
		result["t"] = "result"
		h.sendSeatLocked(m, s, result)
	}

	if defender.hitsTaken >= FleetSize || len(m.seats[shooter].shotsFired) == CellCount {
		h.startRevealLocked(m)
		return nil
	}

	m.turn = i
	for s := range 2 {
		h.sendSeatLocked(m, s, msg{"t": "turn", "yourTurn": m.turn == s})
	}

	return nil
}

func (h *Hub) startRevealLocked(m *Match) {
	m.phase = PhaseReveal
	m.revealDeadline = h.now().Add(answerTimeout)

	for s := range 2 {
		h.sendSeatLocked(m, s, msg{"t": "reveal"})
	}
}

func (h *Hub) revealLocked(m *Match, i int, raw json.RawMessage) error {
	if m == nil {
		return ErrNoMatch
	}

	s := m.seats[i]
	if m.phase != PhaseReveal || s.revealed {
		return ErrWrongPhase
	}

	var cells []opening
	if err := json.Unmarshal(raw, &cells); err != nil || len(cells) != CellCount {
		return ErrBadReveal
	}

	board := make([]int, CellCount)
	opens := true
	for k, cell := range cells {
		if cell.Value == nil || !Opens(s.commitments[k], *cell.Value, cell.Salt) {
			opens = false
			break
		}
		board[k] = *cell.Value
	}

	s.revealed = true
	s.legal = opens && LegalFleet(board)
	if opens {
		s.board = board
	}

	if m.seats[1-i].revealed {
		h.decideLocked(m)
	}

	return nil
}

// decideLocked ends a match in the reveal phase.
func (h *Hub) decideLocked(m *Match) {
	failure := func(s *seat) string {
		switch {
		case !s.revealed:
			return ReasonTimeout
		case !s.legal:
			return ReasonCheating
		}
		return ""
	}

	f0, f1 := failure(m.seats[0]), failure(m.seats[1])

	switch {
	case f0 == "" && f1 == "":
		// The winner sank the other fleet: it took FleetSize hits.
		winner := 0
		if m.seats[0].hitsTaken > m.seats[1].hitsTaken {
			winner = 1
		}
		h.endLocked(m, winner, ReasonSunk)
	case f0 != "" && f1 != "":
		h.endLocked(m, -1, f0)
	case f0 != "":
		h.endLocked(m, 1, f0)
	default:
		h.endLocked(m, 0, f1)
	}
}

// endLocked sends "over" to both players and deletes the match.
// winner is a seat index, or -1 when nobody wins.
func (h *Hub) endLocked(m *Match, winner int, reason string) {
	for s := range 2 {
		if m.seats[s] == nil {
			continue
		}

		result := "opponent"
		switch winner {
		case s:
			result = "you"
		case -1:
			result = "nobody"
		}

		var board any
		if opponent := m.seats[1-s]; opponent != nil && opponent.board != nil {
			board = opponent.board
		}

		h.sendSeatLocked(m, s, msg{"t": "over", "winner": result, "reason": reason, "opponentBoard": board})
	}

	h.deleteMatchLocked(m)
	h.finishedMatches++
}

func (h *Hub) deleteMatchLocked(m *Match) {
	for _, s := range m.seats {
		if s != nil && h.matchOf[s.playerID] == m.id {
			delete(h.matchOf, s.playerID)
		}
	}
	delete(h.matches, m.id)
}

// Tick enforces the time limits. It runs every second.
func (h *Hub) Tick() {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := h.now()
	gone := func(s *seat) bool {
		return s != nil && !s.offlineSince.IsZero() && now.Sub(s.offlineSince) > offlineLimit
	}

	for _, m := range h.matches {
		g0, g1 := gone(m.seats[0]), gone(m.seats[1])

		switch {
		case now.Sub(m.lastActivity) > idleTimeout:
			if m.phase == PhaseWaiting {
				h.deleteMatchLocked(m)
			} else {
				h.endLocked(m, -1, ReasonTimeout)
			}
		case m.phase == PhaseWaiting:
			if g0 {
				h.deleteMatchLocked(m)
			}
		case g0 && g1:
			h.endLocked(m, -1, ReasonForfeit)
		case g0:
			h.endLocked(m, 1, ReasonForfeit)
		case g1:
			h.endLocked(m, 0, ReasonForfeit)
		case m.phase == PhaseBattle && m.pending != nil && now.After(m.pending.deadline):
			h.endLocked(m, m.turn, ReasonTimeout)
		case m.phase == PhaseReveal && now.After(m.revealDeadline):
			h.decideLocked(m)
		}
	}
}

// Stats for /api/battleships/stats.
type Stats struct {
	OnlinePlayers   int
	PendingMatches  int
	OngoingMatches  int
	FinishedMatches int
	TotalMatches    int
}

func (h *Hub) Stats() Stats {
	h.mu.Lock()
	defer h.mu.Unlock()

	s := Stats{
		OnlinePlayers:   len(h.clientOf),
		FinishedMatches: h.finishedMatches,
		TotalMatches:    h.totalMatches,
	}
	for _, m := range h.matches {
		if m.phase == PhaseWaiting {
			s.PendingMatches++
		} else {
			s.OngoingMatches++
		}
	}
	return s
}
