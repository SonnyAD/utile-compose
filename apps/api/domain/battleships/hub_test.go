package battleships

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testHub has a clock the tests move, and player 1 (seat 0) always starts.
func testHub() (*Hub, *time.Time) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	h := NewHub()
	h.now = func() time.Time { return now }
	h.coin = func() bool { return false }
	return h, &now
}

type player struct {
	t     *testing.T
	h     *Hub
	c     *Client
	id    string
	board []int
	salts []string
}

func newPlayer(t *testing.T, h *Hub) *player {
	t.Helper()
	p := &player{t: t, h: h, id: uuid.NewString(), board: standardFleet(t)}
	p.connect()
	return p
}

// connect opens a new connection for the player and says hello.
func (p *player) connect() []msg {
	p.t.Helper()
	p.c = NewClient(p.h, nil)
	p.h.Register(p.c)
	require.NoError(p.t, p.send(msg{"t": "hello", "player": p.id}))
	return p.recv()
}

func (p *player) send(m msg) error {
	data, err := json.Marshal(m)
	require.NoError(p.t, err)
	return p.h.Handle(p.c, data)
}

// recv returns the messages queued for the player, decoded.
func (p *player) recv() []msg {
	var out []msg
	for {
		select {
		case data, ok := <-p.c.Send:
			if !ok {
				return out
			}
			var m msg
			require.NoError(p.t, json.Unmarshal(data, &m))
			out = append(out, m)
		default:
			return out
		}
	}
}

func types(ms []msg) []string {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m["t"].(string))
	}
	return out
}

func last(ms []msg) msg {
	if len(ms) == 0 {
		return nil
	}
	return ms[len(ms)-1]
}

func randomSalt() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (p *player) commit() {
	p.t.Helper()
	p.salts = make([]string, CellCount)
	cells := make([]string, CellCount)
	for i := range cells {
		p.salts[i] = randomSalt()
		cells[i] = Commitment(p.board[i], p.salts[i])
	}
	require.NoError(p.t, p.send(msg{"t": "commit", "cells": cells}))
}

func (p *player) open(x, y int) error {
	i, _ := CellIndex(x, y)
	return p.send(msg{"t": "open", "x": x, "y": y, "value": p.board[i], "salt": p.salts[i]})
}

func (p *player) reveal() error {
	cells := make([]msg, CellCount)
	for i := range cells {
		cells[i] = msg{"value": p.board[i], "salt": p.salts[i]}
	}
	return p.send(msg{"t": "reveal", "cells": cells})
}

// shoot fires at the defender, who answers honestly.
func shoot(t *testing.T, shooter, defender *player, x, y int) msg {
	t.Helper()
	require.NoError(t, shooter.send(msg{"t": "shoot", "x": x, "y": y}))
	assert.Equal(t, msg{"t": "incoming", "x": float64(x), "y": float64(y)}, last(defender.recv()))
	require.NoError(t, defender.open(x, y))
	ms := shooter.recv()
	defender.recv()
	for _, m := range ms {
		if m["t"] == "result" {
			return m
		}
	}
	t.Fatalf("no result in %v", types(ms))
	return nil
}

// battle sets up two players at the start of the battle; a starts.
func battle(t *testing.T, h *Hub) (*player, *player) {
	t.Helper()
	a, b := newPlayer(t, h), newPlayer(t, h)

	require.NoError(t, a.send(msg{"t": "create"}))
	created := last(a.recv())
	assert.Equal(t, "created", created["t"])
	assert.Equal(t, false, created["private"])

	require.NoError(t, b.send(msg{"t": "join"}))
	assert.Equal(t, []string{"opponent"}, types(a.recv()))
	assert.Equal(t, []string{"opponent"}, types(b.recv()))

	a.commit()
	assert.Equal(t, msg{"t": "opponent", "status": "ready"}, last(b.recv()))
	b.commit()
	assert.Equal(t, msg{"t": "battle", "yourTurn": true}, last(a.recv()))
	assert.Equal(t, []msg{{"t": "battle", "yourTurn": false}}, b.recv())

	return a, b
}

// shipCells lists the cells of a board's fleet, as coordinates.
func shipCells(board []int) [][2]int {
	var out [][2]int
	for i, v := range board {
		if v != 0 {
			out = append(out, [2]int{i%GridSize + 1, i/GridSize + 1})
		}
	}
	return out
}

// waterThenShips lists every cell of a board, water first.
func waterThenShips(board []int) [][2]int {
	var water [][2]int
	for i, v := range board {
		if v == 0 {
			water = append(water, [2]int{i%GridSize + 1, i/GridSize + 1})
		}
	}
	return append(water, shipCells(board)...)
}

func Test_FullMatch(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a, b := battle(t, h)

	// a sinks b's fleet while b fires at water.
	targets := shipCells(b.board)
	water := waterThenShips(a.board)
	for k, cell := range targets[:len(targets)-1] {
		r := shoot(t, a, b, cell[0], cell[1])
		assert.Equal(t, true, r["hit"])
		assert.Equal(t, "you", r["shooter"])

		miss := shoot(t, b, a, water[k][0], water[k][1])
		assert.Equal(t, false, miss["hit"])
	}

	// The last ship cell: result, then both are asked for their board.
	lastCell := targets[len(targets)-1]
	require.NoError(t, a.send(msg{"t": "shoot", "x": lastCell[0], "y": lastCell[1]}))
	b.recv()
	require.NoError(t, b.open(lastCell[0], lastCell[1]))
	assert.Equal(t, []string{"result", "reveal"}, types(a.recv()))
	assert.Equal(t, []string{"result", "reveal"}, types(b.recv()))

	require.NoError(t, a.reveal())
	require.NoError(t, b.reveal())

	overA, overB := last(a.recv()), last(b.recv())
	assert.Equal(t, "over", overA["t"])
	assert.Equal(t, "you", overA["winner"])
	assert.Equal(t, ReasonSunk, overA["reason"])
	assert.Len(t, overA["opponentBoard"], CellCount)
	assert.Equal(t, "opponent", overB["winner"])

	s := h.Stats()
	assert.Equal(t, Stats{OnlinePlayers: 2, FinishedMatches: 1, TotalMatches: 1}, s)
}

func Test_SunkAnnounced(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a, b := battle(t, h)

	// The patrol is at (1,9) and (2,9).
	assert.Nil(t, shoot(t, a, b, 1, 9)["sunk"])
	shoot(t, b, a, 10, 10)
	r := shoot(t, a, b, 2, 9)
	assert.Equal(t, "patrol", r["sunk"])
}

func Test_TurnsAndShots(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a, b := battle(t, h)

	assert.ErrorIs(t, b.send(msg{"t": "shoot", "x": 1, "y": 1}), ErrNotYourTurn)
	assert.ErrorIs(t, a.send(msg{"t": "shoot", "x": 0, "y": 1}), ErrBadCell)
	assert.ErrorIs(t, a.send(msg{"t": "shoot", "x": 1, "y": 11}), ErrBadCell)

	require.NoError(t, a.send(msg{"t": "shoot", "x": 1, "y": 1}))
	assert.ErrorIs(t, a.send(msg{"t": "shoot", "x": 2, "y": 1}), ErrNotYourTurn, "one shot per turn")
	assert.ErrorIs(t, b.open(2, 1), ErrUnexpected, "open another cell")
	require.NoError(t, b.open(1, 1))

	shoot(t, b, a, 10, 10)
	assert.ErrorIs(t, a.send(msg{"t": "shoot", "x": 1, "y": 1}), ErrAlreadyShot)
}

func Test_CheatingOpenLoses(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a, b := battle(t, h)

	require.NoError(t, a.send(msg{"t": "shoot", "x": 1, "y": 1}))
	b.recv()

	// (1,1) holds the carrier; b claims water with the same salt.
	i, _ := CellIndex(1, 1)
	require.NoError(t, b.send(msg{"t": "open", "x": 1, "y": 1, "value": 0, "salt": b.salts[i]}))

	assert.Equal(t, msg{"t": "over", "winner": "you", "reason": ReasonCheating, "opponentBoard": nil}, last(a.recv()))
	assert.Equal(t, "opponent", last(b.recv())["winner"])
}

func Test_ShortFleetLosesAtReveal(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a, b := newPlayer(t, h), newPlayer(t, h)

	// b commits a fleet with no patrol: 15 cells, never fully sunk.
	b.board = standardFleet(t)
	for i, v := range b.board {
		if v == 5 {
			b.board[i] = 0
		}
	}

	require.NoError(t, a.send(msg{"t": "create"}))
	require.NoError(t, b.send(msg{"t": "join"}))
	a.commit()
	b.commit()
	a.recv()
	b.recv()

	// a shoots all 100 cells. b shoots a's water first, so 99 shots hit
	// only 16 of a's cells and a's fleet is never sunk.
	targets := waterThenShips(b.board)
	replies := waterThenShips(a.board)
	for k, cell := range targets {
		shoot(t, a, b, cell[0], cell[1])
		if k < len(targets)-1 {
			shoot(t, b, a, replies[k][0], replies[k][1])
		}
	}

	require.NoError(t, a.reveal())
	require.NoError(t, b.reveal())

	over := last(a.recv())
	assert.Equal(t, "you", over["winner"])
	assert.Equal(t, ReasonCheating, over["reason"])
}

func Test_RevealTimeout(t *testing.T) {
	t.Parallel()

	h, now := testHub()
	a, b := battle(t, h)

	targets := shipCells(b.board)
	water := waterThenShips(a.board)
	for k, cell := range targets {
		shoot(t, a, b, cell[0], cell[1])
		if k < len(targets)-1 {
			shoot(t, b, a, water[k][0], water[k][1])
		}
	}

	// The loser does not reveal.
	require.NoError(t, a.reveal())
	*now = now.Add(answerTimeout + time.Second)
	h.Tick()

	assert.Equal(t, msg{"t": "over", "winner": "you", "reason": ReasonTimeout, "opponentBoard": nil}, last(a.recv()))
	assert.Equal(t, "opponent", last(b.recv())["winner"])
}

func Test_AnswerTimeout(t *testing.T) {
	t.Parallel()

	h, now := testHub()
	a, b := battle(t, h)

	require.NoError(t, a.send(msg{"t": "shoot", "x": 1, "y": 1}))
	b.recv()

	*now = now.Add(answerTimeout - time.Second)
	h.Tick()
	assert.Empty(t, a.recv())

	*now = now.Add(2 * time.Second)
	h.Tick()
	over := last(a.recv())
	assert.Equal(t, "you", over["winner"])
	assert.Equal(t, ReasonTimeout, over["reason"])
}

func Test_ReconnectRestoresMatch(t *testing.T) {
	t.Parallel()

	h, now := testHub()
	a, b := battle(t, h)

	shoot(t, a, b, 1, 1)
	require.NoError(t, b.send(msg{"t": "shoot", "x": 5, "y": 5}))
	a.recv()

	// a refreshes the page while a shot waits for an answer.
	h.Unregister(a.c)
	assert.Equal(t, msg{"t": "opponent", "status": "offline"}, last(b.recv()))

	*now = now.Add(offlineLimit - time.Second)
	h.Tick()

	ms := a.connect()
	assert.Equal(t, []string{"welcome", "incoming"}, types(ms))
	state := ms[0]["match"].(map[string]any)
	assert.Equal(t, "battle", state["phase"])
	assert.Equal(t, false, state["yourTurn"])
	assert.Equal(t, true, state["opponentOnline"])
	assert.Equal(t, []any{map[string]any{"shooter": "you", "x": 1.0, "y": 1.0, "hit": true, "sunk": nil}}, state["shots"])
	assert.Equal(t, msg{"t": "opponent", "status": "online"}, last(b.recv()))

	require.NoError(t, a.open(5, 5))
	assert.Equal(t, "result", b.recv()[0]["t"])
}

func Test_OfflineForfeit(t *testing.T) {
	t.Parallel()

	h, now := testHub()
	a, b := battle(t, h)

	h.Unregister(b.c)
	*now = now.Add(offlineLimit + time.Second)
	h.Tick()

	over := last(a.recv())
	assert.Equal(t, "you", over["winner"])
	assert.Equal(t, ReasonForfeit, over["reason"])
	assert.Equal(t, 0, h.Stats().OngoingMatches)
}

func Test_GiveUp(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a, b := battle(t, h)

	require.NoError(t, b.send(msg{"t": "giveup"}))
	assert.Equal(t, msg{"t": "over", "winner": "you", "reason": ReasonGaveUp, "opponentBoard": nil}, last(a.recv()))

	// Both can play again.
	require.NoError(t, a.send(msg{"t": "create"}))
	require.NoError(t, b.send(msg{"t": "join"}))
}

func Test_PrivateMatchByInviteOnly(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a, b, c := newPlayer(t, h), newPlayer(t, h), newPlayer(t, h)

	require.NoError(t, a.send(msg{"t": "create", "private": true}))
	id := last(a.recv())["match"].(string)

	assert.ErrorIs(t, c.send(msg{"t": "join"}), ErrNoPublicMatch)
	assert.ErrorIs(t, a.send(msg{"t": "join", "match": id}), ErrOwnMatch)
	assert.ErrorIs(t, b.send(msg{"t": "join", "match": "nope"}), ErrMatchNotFound)

	require.NoError(t, b.send(msg{"t": "join", "match": id}))
	assert.Equal(t, msg{"t": "opponent", "status": "joined", "match": id}, last(a.recv()))
	assert.Equal(t, msg{"t": "opponent", "status": "joined", "match": id}, last(b.recv()))
	assert.ErrorIs(t, c.send(msg{"t": "join", "match": id}), ErrMatchNotFound, "already full")
}

func Test_RandomJoinSkipsOfflineOwner(t *testing.T) {
	t.Parallel()

	h, now := testHub()
	a, b := newPlayer(t, h), newPlayer(t, h)

	require.NoError(t, a.send(msg{"t": "create"}))
	h.Unregister(a.c)
	assert.ErrorIs(t, b.send(msg{"t": "join"}), ErrNoPublicMatch)

	*now = now.Add(offlineLimit + time.Second)
	h.Tick()
	assert.Equal(t, 0, h.Stats().PendingMatches)
}

func Test_CommitRules(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a, b := newPlayer(t, h), newPlayer(t, h)

	require.NoError(t, a.send(msg{"t": "create"}))
	assert.ErrorIs(t, a.send(msg{"t": "commit", "cells": []string{}}), ErrWrongPhase, "no opponent yet")

	require.NoError(t, b.send(msg{"t": "join"}))
	assert.ErrorIs(t, a.send(msg{"t": "commit", "cells": []string{"abc"}}), ErrBadCommit)

	a.commit()
	assert.ErrorIs(t, a.send(msg{"t": "commit", "cells": make([]string, CellCount)}), ErrWrongPhase, "commitments are final")
	assert.ErrorIs(t, a.send(msg{"t": "create"}), ErrInMatch)
}

func Test_NewTabReplacesOld(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	a := newPlayer(t, h)
	old := a.c

	a.connect()
	assert.Equal(t, 1, h.Stats().OnlinePlayers)

	data, _ := json.Marshal(msg{"t": "create"})
	assert.ErrorIs(t, h.Handle(old, data), ErrNotSignedIn)

	// The old tab closing does not take the player offline.
	h.Unregister(old)
	assert.Equal(t, 1, h.Stats().OnlinePlayers)
}

// Nothing a browser sends can crash the hub.
func Test_GarbageIsRefused(t *testing.T) {
	t.Parallel()

	h, _ := testHub()
	c := NewClient(h, nil)
	h.Register(c)

	for _, raw := range []string{
		``, `null`, `[]`, `"hello"`, `{}`, `{"t":"create"}`, `{"t":"hello"}`,
		`{"t":"hello","player":"not-a-uuid"}`, `{"t":"shoot","x":1,"y":1}`,
	} {
		assert.NotPanics(t, func() { assert.Error(t, h.Handle(c, []byte(raw)), raw) })
	}

	p := &player{t: t, h: h, c: c, id: uuid.NewString()}
	require.NoError(t, p.send(msg{"t": "hello", "player": p.id}))

	for _, m := range []msg{
		{"t": "explode"}, {"t": "giveup"}, {"t": "emoji", "emoji": "😜"},
		{"t": "commit", "cells": "x"}, {"t": "shoot", "x": 1, "y": 1},
		{"t": "open", "x": 1, "y": 1, "value": 1, "salt": "x"},
		{"t": "reveal", "cells": 5}, {"t": "join", "match": 12},
	} {
		assert.NotPanics(t, func() { assert.Error(t, p.send(m), fmt.Sprint(m)) })
	}

	require.NoError(t, p.send(msg{"t": "create"}))
	for _, m := range []msg{
		{"t": "emoji", "emoji": "😜"}, {"t": "open", "x": 1, "y": 1},
		{"t": "reveal", "cells": []any{}},
	} {
		assert.NotPanics(t, func() { assert.Error(t, p.send(m), fmt.Sprint(m)) })
	}
}

// Run with -race: many matches at once, with the ticker running.
func Test_ConcurrentMatches(t *testing.T) {
	t.Parallel()

	h := NewHub()
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				h.Tick()
				_ = h.Stats()
			}
		}
	}()

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			c := NewClient(h, nil)
			h.Register(c)
			done := make(chan struct{})
			go func() {
				for range c.Send {
				}
				close(done)
			}()

			send := func(m msg) {
				data, _ := json.Marshal(m)
				_ = h.Handle(c, data)
			}

			send(msg{"t": "hello", "player": uuid.NewString()})
			if i%2 == 0 {
				send(msg{"t": "create"})
			} else {
				send(msg{"t": "join"})
			}
			cells := make([]string, CellCount)
			for k := range cells {
				cells[k] = Commitment(0, randomSalt())
			}
			send(msg{"t": "commit", "cells": cells})
			for x := 1; x <= GridSize; x++ {
				send(msg{"t": "shoot", "x": x, "y": 1})
				send(msg{"t": "emoji", "emoji": "🫡"})
			}
			send(msg{"t": "giveup"})
			h.Unregister(c)
			<-done
		})
	}

	wg.Wait()
	close(stop)
	assert.Equal(t, 0, h.Stats().OnlinePlayers)
}

// The largest message a browser sends must fit the websocket read limit.
func Test_RevealFitsInOneMessage(t *testing.T) {
	t.Parallel()

	cells := make([]msg, CellCount)
	for i := range cells {
		cells[i] = msg{"value": 5, "salt": randomSalt()}
	}
	data, err := json.Marshal(msg{"t": "reveal", "cells": cells})
	require.NoError(t, err)

	assert.Less(t, len(data), maxMessageSize)
	t.Logf("full reveal: %d bytes", len(data))
}
