package entities

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
	"utile.space/api/domain/valueobjects"
)

var (
	r = regexp.MustCompile(`^(commit|emoji|giveup|hit|join|lose|miss|proof|prove|shoot|signin|nickname|startgame)(\s+([0-9a-f-]*))?(\s+([0-9]+,[0-9]+))?(\s+([\x{1F600}-\x{1F6FF}|[\x{2600}-\x{26FF}]|[\x{1FAE3}]|[\x{1F92F}]|[\x{1FAE1}]|[\x{1F6DF}]))?(\s+(.+))?$`)

	commitmentPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	playerIDPattern   = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

var (
	ErrCommandNotRecognized = errors.New("command not recognized")
	ErrCannotReachOpponent  = errors.New("cannot reach opponent")
	ErrCannotParseCoords    = errors.New("cannot parse coords")
	ErrInvalidCommitment    = errors.New("invalid commitment")
	ErrInvalidPlayerID      = errors.New("invalid player ID")
)

// Pause between "battlestart" and the first "turn", as before the hub was locked.
var battleStartDelay = time.Second

// parseCell reads "x,y" into a commitment index.
func parseCell(coords string) (int, error) {
	spt := strings.Split(coords, ",")
	if len(spt) != 2 {
		return 0, ErrCannotParseCoords
	}
	x, err := strconv.Atoi(spt[0])
	if err != nil {
		return 0, errors.Join(ErrCannotParseCoords, err)
	}
	y, err := strconv.Atoi(spt[1])
	if err != nil {
		return 0, errors.Join(ErrCannotParseCoords, err)
	}
	return CellIndex(x, y)
}

// EvaluateRPC runs one command received from the client.
// Every failure answers "nack" and returns an error; nothing in a message can
// make it panic.
func (c *Client) EvaluateRPC(command string) error {
	err := c.evaluate(command)
	if err != nil {
		c.Hub.Reply(c, valueobjects.RPC_NACK.Export())
	}
	return err
}

//nolint:gocyclo
func (c *Client) evaluate(command string) error {
	subMatch := r.FindStringSubmatch(command)
	if subMatch == nil {
		return ErrCommandNotRecognized
	}

	log.Debug("RPC " + subMatch[1])

	hub := c.Hub
	ack := valueobjects.RPC_ACK.Export()

	switch subMatch[1] {
	case "commit":
		index, err := parseCell(subMatch[5])
		if err != nil {
			return err
		}
		if !commitmentPattern.MatchString(subMatch[3]) {
			return ErrInvalidCommitment
		}
		if err := hub.MessageOpponent(c, command); err != nil {
			return errors.Join(ErrCannotReachOpponent, err)
		}
		started, err := hub.PlayerCommit(c, subMatch[3], index)
		if err != nil {
			return err
		}
		hub.Reply(c, ack)
		if started {
			hub.StartBattle(c)
			time.Sleep(battleStartDelay)
			hub.FirstTurn(c)
		}
	case "emoji":
		if subMatch[7] == "" {
			return ErrCommandNotRecognized
		}
		if err := hub.MessageOpponent(c, "receive "+subMatch[7]); err != nil {
			return errors.Join(ErrCannotReachOpponent, err)
		}
	case "giveup":
		return hub.EndMatch(c, "gaveup")
	case "lose":
		return hub.EndMatch(c, "lose")
	case "hit", "miss":
		if _, err := parseCell(subMatch[5]); err != nil {
			return err
		}
		if err := hub.MessageOpponent(c, command); err != nil {
			return errors.Join(ErrCannotReachOpponent, err)
		}
		hub.Reply(c, []byte("turn"))
	case "proof", "prove":
		if err := hub.MessageOpponent(c, command); err != nil {
			return errors.Join(ErrCannotReachOpponent, err)
		}
	case "shoot":
		if _, err := parseCell(subMatch[5]); err != nil {
			return err
		}
		if err := hub.MessageOpponent(c, "shot "+subMatch[5]); err != nil {
			return errors.Join(ErrCannotReachOpponent, err)
		}
	case "join":
		if _, err := hub.QuickMatch(c); err != nil {
			return err
		}
		hub.Reply(c, ack)
	case "signin":
		if !playerIDPattern.MatchString(subMatch[3]) {
			return ErrInvalidPlayerID
		}
		hub.SignIn(c, subMatch[3])
		hub.Reply(c, ack)
	case "nickname":
		if err := hub.SetNickname(c, subMatch[9]); err != nil {
			return err
		}
		hub.Reply(c, ack)
	case "startgame":
		if _, err := hub.NewMatch(c); err != nil {
			return err
		}
		hub.Reply(c, ack)
	default:
		return ErrCommandNotRecognized
	}

	return nil
}
