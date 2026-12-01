# Battleships protocol (v2)

How two browsers play Battleships through the API, with the server as referee.
The server never sees a fleet during the battle: it only holds commitments, and
checks each answer against them. Both fleets are revealed and checked when the
match ends.

The computer opponent runs entirely in the browser and does not use this
protocol.

## Rules

- 10×10 grid, cells `x` (columns 1–10) and `y` (rows A–J, sent as 1–10).
- Five ships, placed in straight lines, no overlap; touching is allowed:

  | id | ship       | length |
  | -- | ---------- | ------ |
  | 1  | carrier    | 5      |
  | 2  | battleship | 4      |
  | 3  | destroyer  | 3      |
  | 4  | submarine  | 3      |
  | 5  | patrol     | 2      |

- One shot per turn, hit or miss, as in the classic rules (an extra shot on a
  hit is only a house rule).
- A player wins when all 17 cells of the opponent's fleet are hit.

## Commitments

Each cell has a value: `0` for water, or the id of the ship on it (`1`–`5`).

For each of the 100 cells the browser draws a salt of 32 random bytes
(`crypto.getRandomValues`), written as 64 lowercase hex characters, and sends:

```text
commitment = hex(sha256(utf8("<value>:<salt>")))
```

Board and salts stay in the browser (`localStorage`, so a refresh does not lose
them). Opening a cell means sending its value and salt; anyone can recompute the
hash.

The server learns a ship id only for cells that were hit, and tells the shooter
only hit, miss or sunk. Ship ids let the server announce a sinking itself,
without trusting the defender.

## Transport

- Websocket at `/api/battleships/v2/ws`. The v1 endpoint `/api/battleships/ws`
  and its text commands are removed.
- One JSON object per websocket message, with a type field `t`.
- Messages up to 16 KiB (a full reveal is about 8.7 KB).
- Any invalid message gets `{"t":"error","code":"…"}` and changes nothing.

## Messages

### Browser → server

| `t`      | fields                              | when                                   |
| -------- | ----------------------------------- | -------------------------------------- |
| `hello`  | `player` (UUID kept in localStorage) | first message on every connection      |
| `create` | `private` (bool)                    | open a match; private = invite link only |
| `join`   | `match` (optional)                  | join that match, or any public one     |
| `leave`  |                                     | leave a match nobody has joined yet    |
| `commit` | `cells`: 100 commitments            | once, fleet placed; index = (x-1) + (y-1)×10 |
| `shoot`  | `x`, `y`                            | on your turn, a cell not shot yet      |
| `open`   | `x`, `y`, `value`, `salt`           | answer to `incoming`                   |
| `reveal` | `cells`: 100 × `{value, salt}`      | answer to `reveal`                     |
| `emoji`  | `emoji` (one of 😜 🫡 😵 🤯 🫣 🛟)  | during a match                         |
| `giveup` |                                     | during a match                         |

### Server → browser

| `t`        | fields                                                        | meaning                                    |
| ---------- | ------------------------------------------------------------- | ------------------------------------------ |
| `welcome`  | `match`: `null` or the match state (below)                    | answer to `hello`, restores a match after a refresh |
| `created`  | `match`, `private`                                            | match open, waiting for an opponent        |
| `opponent` | `status`: `joined`, `ready`, `offline`, `online`; `match` with `joined` | what the opponent did; `joined` gives both players the match ID |
| `battle`   | `yourTurn`                                                    | both fleets committed, battle starts       |
| `incoming` | `x`, `y`                                                      | you were shot at: answer with `open`       |
| `result`   | `shooter` (`you`/`opponent`), `x`, `y`, `hit`, `sunk` (ship name or `null`) | outcome of a shot, sent to both |
| `turn`     | `yourTurn`                                                    | whose turn it is now                       |
| `reveal`   |                                                               | match over, send your full board           |
| `over`     | `winner` (`you`, `opponent`, or `nobody` when both failed), `reason`, `opponentBoard` (100 values or `null`) | final result |
| `emoji`    | `emoji`                                                       | from the opponent                          |
| `error`    | `code`                                                        | the last message was refused               |

Match state in `welcome`: `id`, `private`, `phase` (`waiting`, `placing`,
`battle`, `reveal`), `opponentOnline`, `yourTurn`, `youCommitted`,
`opponentCommitted`, and the `shots` both ways (`x`, `y`, `hit`, `sunk`).
With the board kept in localStorage, this redraws everything.

## A match

1. A creates a match (`create`). Public: anyone using "Join a random game" can
   get it. Private: the page shows a link `utile.space/battleships?match=<id>`.
2. B joins (`join`). Both get `opponent joined`: the placing phase starts.
3. Each browser sends `commit` when its fleet is placed. Commitments can no
   longer change. The other one gets `opponent ready`.
4. With both committed, the server draws who starts (`crypto/rand`) and sends
   `battle`.
5. A turn: the shooter sends `shoot`. The server sends `incoming` to the
   defender, who answers `open`. The server checks the opening against the
   commitment, then sends `result` to both and `turn` to both.
6. When the 17th cell of a fleet is hit, the server sends `reveal` to both.
   Each browser sends its whole board. The server checks every cell against its
   commitment, and checks that each board is a legal fleet. Then it sends
   `over` with the opponent's board, so each player sees where the ships were.

## Fair play

The server ends the match against a player who:

| does                                                   | `reason`   |
| ------------------------------------------------------ | ---------- |
| opens a cell that does not match its commitment       | `cheating` |
| reveals a board that is not a legal fleet (missing cells, wrong lengths, bent or overlapping ships) | `cheating` |
| does not answer `incoming` or `reveal` within 30 s     | `timeout`  |
| stays offline more than 30 s during a match            | `forfeit`  |
| gives up                                               | `gaveup`   |

Otherwise `reason` is `sunk`. On a give-up, timeout or forfeit, the remaining
player still gets the opponent's board if they had revealed it, otherwise
`null`.

A fleet with fewer than 17 cells would make its owner unsinkable. The battle
stops when a player has shot all 100 cells: then both boards are revealed,
and the short fleet loses as `cheating`.

## Server limits

- One match per player. `create` or `join` leaves a match still waiting.
- Matches with no activity for an hour are deleted.
- Stats (`/api/battleships/stats`) keep their fields.
