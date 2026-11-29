package entities

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	log "github.com/sirupsen/logrus"
	"utile.space/api/domain/valueobjects"
)

var (
	r = regexp.MustCompile(`^(commit|emoji|giveup|hit|join|lose|miss|proof|prove|shoot|signin|nickname|startgame)(\s+([0-9a-f-]*))?(\s+([0-9]+,[0-9]+))?(\s+([\x{1F600}-\x{1F6FF}|[\x{2600}-\x{26FF}]|[\x{1FAE3}]|[\x{1F92F}]|[\x{1FAE1}]|[\x{1F6DF}]))?(\s+(.+))?$`)
)

var (
	ErrCommandNotRecognized = errors.New("command not recognized")
	ErrCannotReachOpponent  = errors.New("cannot reach opponent")
	ErrCannotParseCoords    = errors.New("cannot parse coords")
	ErrUnexpected           = errors.New("unexpected error")
)

//nolint:gocyclo
func (c *Client) EvaluateRPC(command string) error {
	subMatch := r.FindStringSubmatch(command)
	if subMatch == nil {
		return errors.Join(ErrCommandNotRecognized, errors.New(command))
	}

	log.Debug("RPC " + subMatch[0])

	hub := c.Hub

	switch subMatch[1] {
	case "commit":
		spt := strings.Split(subMatch[5], ",")
		if len(spt) != 2 {
			return ErrCannotParseCoords
		}
		x, err := strconv.Atoi(spt[0])
		if err != nil {
			return errors.Join(ErrCannotParseCoords, err)
		}
		y, err := strconv.Atoi(spt[1])
		if err != nil {
			return errors.Join(ErrCannotParseCoords, err)
		}
		index := (x - 1) + (y-1)*10

		err = hub.MessageOpponent(c.PlayerID, hub.players[c.PlayerID].CurrentMatchID, command)
		if err != nil {
			c.Send <- valueobjects.RPC_NACK.Export()
			return errors.Join(ErrCannotReachOpponent, err)
		}
		hub.PlayerCommit(hub.players[c.PlayerID].CurrentMatchID, c.PlayerID, subMatch[3], index)
		c.Send <- valueobjects.RPC_ACK.Export()
	case "emoji":
		err := hub.MessageOpponent(c.PlayerID, hub.players[c.PlayerID].CurrentMatchID, "receive "+subMatch[7])
		if err != nil {
			c.Send <- valueobjects.RPC_NACK.Export()
			return errors.Join(ErrCannotReachOpponent, err)
		}
	case "giveup":
		hub.EndMatch(c.PlayerID, "gaveup")
	case "hit":
		err := hub.MessageOpponent(c.PlayerID, hub.players[c.PlayerID].CurrentMatchID, command)
		if err != nil {
			c.Send <- valueobjects.RPC_NACK.Export()
			return errors.Join(ErrCannotReachOpponent, err)
		}
		c.Send <- []byte("turn")
	case "join":
		matchID, err := hub.QuickMatch(c.PlayerID)
		if err != nil {
			c.Send <- valueobjects.RPC_NACK.Export()
		}
		hub.players[c.PlayerID].CurrentMatchID = matchID
		c.Send <- valueobjects.RPC_ACK.Export()
	case "lose":
		hub.EndMatch(c.PlayerID, "lose")
	case "miss":
		err := hub.MessageOpponent(c.PlayerID, hub.players[c.PlayerID].CurrentMatchID, command)
		if err != nil {
			c.Send <- valueobjects.RPC_NACK.Export()
			return errors.Join(ErrCannotReachOpponent, err)
		}
		c.Send <- []byte("turn")
	case "proof":
		err := hub.MessageOpponent(c.PlayerID, hub.players[c.PlayerID].CurrentMatchID, command)
		if err != nil {
			c.Send <- valueobjects.RPC_NACK.Export()
			return errors.Join(ErrCannotReachOpponent, err)
		}
	case "prove":
		err := hub.MessageOpponent(c.PlayerID, hub.players[c.PlayerID].CurrentMatchID, command)
		if err != nil {
			c.Send <- valueobjects.RPC_NACK.Export()
			return errors.Join(ErrCannotReachOpponent, err)
		}
	case "shoot":
		err := hub.MessageOpponent(c.PlayerID, hub.players[c.PlayerID].CurrentMatchID, "shot "+subMatch[5])
		if err != nil {
			c.Send <- valueobjects.RPC_NACK.Export()
			return errors.Join(ErrCannotReachOpponent, err)
		}
	case "signin":
		c.SetPlayerID(subMatch[3])
		hub.RecordPlayer(c.PlayerID, c)
		c.Send <- valueobjects.RPC_ACK.Export()
	case "nickname":
		c.Send <- valueobjects.RPC_ACK.Export()
		hub.players[c.PlayerID].SetNickname(subMatch[9])
	case "startgame":
		matchID := hub.NewMatch(c.PlayerID)
		hub.players[c.PlayerID].CurrentMatchID = matchID
		c.Send <- valueobjects.RPC_ACK.Export()
	default:
		return ErrCommandNotRecognized
	}

	return nil
}
