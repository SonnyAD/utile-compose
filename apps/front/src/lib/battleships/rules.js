// Battleships rules, shared by the computer opponent and online matches.
// Cells use 1-based coordinates: x is the column (1–10), y the row (A–J).

export const GRID = 10;
export const CELLS = GRID * GRID;

/** @typedef {{ id: number, name: string, length: number }} Ship */
/** @typedef {{ id: number, x: number, y: number, vertical: boolean }} Placement */

/** @type {Ship[]} */
export const SHIPS = [
	{ id: 1, name: 'carrier', length: 5 },
	{ id: 2, name: 'battleship', length: 4 },
	{ id: 3, name: 'destroyer', length: 3 },
	{ id: 4, name: 'submarine', length: 3 },
	{ id: 5, name: 'patrol', length: 2 }
];

export const FLEET_SIZE = SHIPS.reduce((total, ship) => total + ship.length, 0);

const ROWS = 'ABCDEFGHIJ';

/** @param {number} id */
export function shipById(id) {
	return SHIPS.find((ship) => ship.id === id);
}

/**
 * @param {number} x
 * @param {number} y
 */
export function cellIndex(x, y) {
	return x - 1 + (y - 1) * GRID;
}

/** @param {number} index */
export function cellAt(index) {
	return { x: (index % GRID) + 1, y: Math.floor(index / GRID) + 1 };
}

/**
 * The name players read, row letter then column: "B7".
 * @param {number} x
 * @param {number} y
 */
export function cellName(x, y) {
	return ROWS[y - 1] + x;
}

/**
 * Cells covered by a placement, or null when it leaves the grid.
 * @param {Placement} placement
 */
export function placementCells({ id, x, y, vertical }) {
	const ship = shipById(id);
	if (!ship) return null;

	const cells = [];
	for (let k = 0; k < ship.length; k++) {
		const cx = vertical ? x : x + k;
		const cy = vertical ? y + k : y;
		if (cx < 1 || cx > GRID || cy < 1 || cy > GRID) return null;
		cells.push(cellIndex(cx, cy));
	}
	return cells;
}

/**
 * The board of a fleet: 0 for water, the ship id elsewhere. Null when a ship
 * leaves the grid or two ships overlap.
 * @param {Placement[]} placements
 */
export function boardOf(placements) {
	const board = new Array(CELLS).fill(0);
	for (const placement of placements) {
		const cells = placementCells(placement);
		if (!cells) return null;
		for (const i of cells) {
			if (board[i] !== 0) return null;
			board[i] = placement.id;
		}
	}
	return board;
}

/**
 * A legal fleet has the five ships, each once, in the grid, without overlap.
 * @param {Placement[]} placements
 */
export function isLegalFleet(placements) {
	const ids = placements.map((p) => p.id).sort();
	return ids.join() === SHIPS.map((s) => s.id).join() && boardOf(placements) !== null;
}

/**
 * Placements drawn from a board, for an opponent's fleet revealed at the end.
 * @param {number[]} board
 * @returns {Placement[]}
 */
export function placementsFromBoard(board) {
	/** @type {Placement[]} */
	const placements = [];
	for (const ship of SHIPS) {
		/** @type {number[]} */
		const cells = [];
		board.forEach((value, i) => value === ship.id && cells.push(i));
		if (cells.length === 0) continue;
		const { x, y } = cellAt(cells[0]);
		placements.push({
			id: ship.id,
			x,
			y,
			vertical: cells.length > 1 && cells[1] - cells[0] === GRID
		});
	}
	return placements;
}

/** @param {number} max exclusive */
export function randomInt(max) {
	// Rejection sampling keeps every value equally likely.
	const limit = Math.floor(0x100000000 / max) * max;
	const word = new Uint32Array(1);
	do crypto.getRandomValues(word);
	while (word[0] >= limit);
	return word[0] % max;
}

/**
 * A random legal fleet.
 * @returns {Placement[]}
 */
export function randomFleet() {
	for (;;) {
		/** @type {Placement[]} */
		const placements = [];
		for (const ship of SHIPS) {
			for (let attempt = 0; attempt < 100; attempt++) {
				const vertical = randomInt(2) === 1;
				const span = GRID - ship.length + 1;
				const placement = {
					id: ship.id,
					x: vertical ? randomInt(GRID) + 1 : randomInt(span) + 1,
					y: vertical ? randomInt(span) + 1 : randomInt(GRID) + 1,
					vertical
				};
				if (boardOf([...placements, placement])) {
					placements.push(placement);
					break;
				}
			}
		}
		if (placements.length === SHIPS.length) return placements;
	}
}
