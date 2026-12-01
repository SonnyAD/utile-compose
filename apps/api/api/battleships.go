package api

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"utile.space/api/domain/battleships"
	"utile.space/api/utils"
)

var (
	hub     *battleships.Hub
	hubOnce sync.Once
)

func getHub() *battleships.Hub {
	hubOnce.Do(func() {
		hub = battleships.NewHub()
		go func() {
			for range time.Tick(time.Second) {
				hub.Tick()
			}
		}()
	})
	return hub
}

var upgraderBattleShips = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// @Summary		BattleshipsWebsocket to play battleships against another player
// @Description	Websocket for a Battleships match refereed by the server, one JSON message per frame. See docs/battleships-protocol.md in the repository.
// @Tags			battleships
// @Success		101
// @Router			/battleships/v2/ws [get]
func BattleshipsWebsocket(w http.ResponseWriter, r *http.Request) {
	c, err := upgraderBattleShips.Upgrade(w, r, nil)
	if err != nil {
		fmt.Print("upgrade:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer c.Close()

	client := battleships.NewClient(getHub(), c)
	getHub().Register(client)

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		client.WritePump()
		wg.Done()
	}()

	go func() {
		client.ReadPump()
		wg.Done()
	}()

	wg.Wait()
}

// @Summary		BattleshipsStats to get stats on the multiplayer state of the game
// @Description	To get stats on multiplayer state of the battleships game
// @Tags			battleships
// @Success		200	{object}	StatsResult
// @Router			/battleships/stats [get]
func BattleshipsStats(w http.ResponseWriter, r *http.Request) {
	s := getHub().Stats()
	stats := StatsResult{
		OnlinePlayersCount:   s.OnlinePlayers,
		PendingMatchesCount:  s.PendingMatches,
		OngoingMatchesCount:  s.OngoingMatches,
		FinishedMatchesCount: s.FinishedMatches,
		TotalMatchesCount:    s.TotalMatches,
	}

	utils.Output(w, r.Header["Accept"], stats, strconv.Itoa(stats.OnlinePlayersCount))
}

type StatsResult struct {
	XMLName              xml.Name `json:"-" xml:"stats" yaml:"-"`
	OnlinePlayersCount   int      `json:"onlinePlayers" xml:"OnlinePlayers" yaml:"onlinePlayers"`
	PendingMatchesCount  int      `json:"pendingMatches" xml:"PendingMatches" yaml:"pendingMatches"`
	OngoingMatchesCount  int      `json:"ongoingMatches" xml:"OngoingMatches" yaml:"ongoingMatches"`
	FinishedMatchesCount int      `json:"finishedMatches" xml:"FinishedMatches" yaml:"finishedMatches"`
	TotalMatchesCount    int      `json:"totalMatches" xml:"TotalMatches" yaml:"totalMatches"`
}
