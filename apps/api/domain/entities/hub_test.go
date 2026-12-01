package entities

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testCommitment = "03c28c828cc2b2558d975399118363de6dbf96a7ac82dfa53621c524319349a1"

func init() {
	battleStartDelay = 0
}

// newTestClient registers a client with no websocket behind it.
func newTestClient(h *Hub) *Client {
	c := NewClient(h, nil)
	h.Register(c)
	return c
}

// drain returns the messages queued for a client.
func drain(c *Client) []string {
	var out []string
	for {
		select {
		case m, ok := <-c.Send:
			if !ok {
				return out
			}
			out = append(out, string(m))
		default:
			return out
		}
	}
}

func signIn(t *testing.T, c *Client) {
	t.Helper()
	require.NoError(t, c.EvaluateRPC("signin "+uuid.NewString()))
	drain(c)
}

func Test_CountOnlinePlayers(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	assert.Equal(t, 0, hub.CountOnlinePlayers())

	c1 := newTestClient(hub)
	c2 := newTestClient(hub)
	id := uuid.NewString()

	require.NoError(t, c1.EvaluateRPC("signin "+id))
	assert.Equal(t, 1, hub.CountOnlinePlayers())

	// The same player signing in again from another tab counts once.
	require.NoError(t, c2.EvaluateRPC("signin "+id))
	assert.Equal(t, 1, hub.CountOnlinePlayers())

	// The old tab closing does not sign out the new one.
	hub.Unregister(c1)
	assert.Equal(t, 1, hub.CountOnlinePlayers())

	hub.Unregister(c2)
	assert.Equal(t, 0, hub.CountOnlinePlayers())
}

// Each of these crashed the whole API before the hub was hardened.
func Test_EvaluateRPC_RejectsWithoutPanicking(t *testing.T) {
	t.Parallel()

	tt := map[string]struct {
		signedIn bool
		command  string
	}{
		"nickname before signin":  {false, "nickname x"},
		"giveup before signin":    {false, "giveup"},
		"lose before signin":      {false, "lose"},
		"join before signin":      {false, "join"},
		"startgame before signin": {false, "startgame"},
		"commit before signin":    {false, "commit " + testCommitment + " 1,1"},
		"shoot before signin":     {false, "shoot 1,1"},
		"empty signin":            {false, "signin"},
		"not a uuid signin":       {false, "signin abc"},
		"giveup with no match":    {true, "giveup"},
		"commit with no match":    {true, "commit " + testCommitment + " 1,1"},
		"commit out of grid":      {true, "commit " + testCommitment + " 99,99"},
		"commit at zero":          {true, "commit " + testCommitment + " 0,0"},
		"commit huge coords":      {true, "commit " + testCommitment + " 99999999999999999999,1"},
		"commit bad hash":         {true, "commit abc 1,1"},
		"shoot out of grid":       {true, "shoot 11,1"},
		"hit with no match":       {true, "hit 1,1"},
		"emoji with no match":     {true, "emoji 😜"},
		"unknown command":         {true, "explode"},
		"empty command":           {true, ""},
	}

	for name, tc := range tt {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			hub := NewHub()
			c := newTestClient(hub)
			if tc.signedIn {
				signIn(t, c)
			}

			assert.NotPanics(t, func() {
				assert.Error(t, c.EvaluateRPC(tc.command))
			})
			assert.Equal(t, []string{"nack"}, drain(c))
		})
	}
}

func Test_JoinWithoutPendingMatch(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	c := newTestClient(hub)
	signIn(t, c)

	assert.ErrorIs(t, c.EvaluateRPC("join"), ErrNoPendingMatchFound)
	assert.Equal(t, []string{"nack"}, drain(c))
}

func Test_CannotJoinOwnMatch(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	c := newTestClient(hub)
	signIn(t, c)

	require.NoError(t, c.EvaluateRPC("startgame"))
	assert.ErrorIs(t, c.EvaluateRPC("join"), ErrNoPendingMatchFound)
}

func Test_StartgameTwiceKeepsOnePendingMatch(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	c := newTestClient(hub)
	signIn(t, c)

	require.NoError(t, c.EvaluateRPC("startgame"))
	require.NoError(t, c.EvaluateRPC("startgame"))

	assert.Equal(t, 1, hub.CountPendingMatches())
}

// commitBoard sends the 100 commitments of a fleet.
func commitBoard(t *testing.T, c *Client) {
	t.Helper()
	for x := 1; x <= gridSize; x++ {
		for y := 1; y <= gridSize; y++ {
			require.NoError(t, c.EvaluateRPC(fmt.Sprintf("commit %s %d,%d", testCommitment, x, y)))
		}
	}
}

func Test_FullMatch(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	p1 := newTestClient(hub)
	p2 := newTestClient(hub)
	signIn(t, p1)
	signIn(t, p2)

	require.NoError(t, p1.EvaluateRPC("startgame"))
	assert.Equal(t, []string{"ack"}, drain(p1))
	assert.Equal(t, 1, hub.CountPendingMatches())

	require.NoError(t, p2.EvaluateRPC("join"))
	assert.Equal(t, []string{"joined"}, drain(p1))
	assert.Equal(t, []string{"youjoined", "ack"}, drain(p2))
	assert.Equal(t, 1, hub.CountOngoingMatches())

	commitBoard(t, p1)
	commitBoard(t, p2)

	m1, m2 := drain(p1), drain(p2)
	assert.Contains(t, m1, "battlestart")
	assert.Contains(t, m2, "battlestart")

	turns := 0
	for _, m := range append(m1, m2...) {
		if m == "turn" {
			turns++
		}
	}
	assert.Equal(t, 1, turns, "exactly one player gets the first turn")

	require.NoError(t, p1.EvaluateRPC("shoot 3,4"))
	assert.Equal(t, []string{"shot 3,4"}, drain(p2))

	require.NoError(t, p2.EvaluateRPC("miss 3,4"))
	assert.Equal(t, []string{"miss 3,4"}, drain(p1))
	assert.Equal(t, []string{"turn"}, drain(p2))

	require.NoError(t, p2.EvaluateRPC("emoji 🫡"))
	assert.Equal(t, []string{"receive 🫡"}, drain(p1))

	require.NoError(t, p2.EvaluateRPC("lose"))
	assert.Equal(t, []string{"lose"}, drain(p1))
	assert.Equal(t, 0, hub.CountOngoingMatches())
	assert.Equal(t, 1, hub.CountFinishedMatches())
	assert.Equal(t, 1, hub.CountTotalMatches())

	// Both players are free to play again.
	require.NoError(t, p1.EvaluateRPC("startgame"))
	require.NoError(t, p2.EvaluateRPC("join"))
}

func Test_PruneDropsIdleMatches(t *testing.T) {
	t.Parallel()

	now := time.Now()
	hub := NewHub()
	hub.now = func() time.Time { return now }

	c := newTestClient(hub)
	signIn(t, c)
	require.NoError(t, c.EvaluateRPC("startgame"))

	hub.Prune()
	assert.Equal(t, 1, hub.CountPendingMatches())

	now = now.Add(matchIdleTimeout + time.Minute)
	hub.Prune()
	assert.Equal(t, 0, hub.CountPendingMatches())
}

func Test_SlowClientIsDroppedNotBlocking(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	c := newTestClient(hub)
	signIn(t, c)

	for range cap(c.Send) + 10 {
		hub.Reply(c, []byte("x"))
	}

	// The channel was closed once, and later sends are ignored.
	assert.Len(t, drain(c), cap(c.Send))
	assert.NotPanics(t, func() { hub.Reply(c, []byte("x")) })
	assert.NotPanics(t, func() { hub.Unregister(c) })
	assert.Equal(t, 0, hub.CountOnlinePlayers())
}

// Run with -race: many players playing, chatting and leaving at once.
func Test_ConcurrentPlayers(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	var wg sync.WaitGroup

	for i := range 20 {
		wg.Go(func() {
			c := newTestClient(hub)
			done := make(chan struct{})
			go func() {
				for range c.Send {
				}
				close(done)
			}()

			_ = c.EvaluateRPC("signin " + uuid.NewString())
			if i%2 == 0 {
				_ = c.EvaluateRPC("startgame")
			} else {
				_ = c.EvaluateRPC("join")
			}
			for x := 1; x <= gridSize; x++ {
				_ = c.EvaluateRPC(fmt.Sprintf("commit %s %d,1", testCommitment, x))
				_ = c.EvaluateRPC(fmt.Sprintf("shoot %d,2", x))
				_ = c.EvaluateRPC("emoji 😜")
			}
			_ = hub.CountOngoingMatches()
			hub.Prune()
			_ = c.EvaluateRPC("giveup")
			hub.Unregister(c)
			<-done
		})
	}

	wg.Wait()
	assert.Equal(t, 0, hub.CountOnlinePlayers())
}
