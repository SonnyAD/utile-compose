// The computer opponent. It sees only what a human sees: hit, miss, and the
// name of a ship when it sinks.
//
// Hunt: fire at random on a checkerboard (every ship covers at least one of
// its cells). Target: after a hit, try the neighbours; with two hits in a
// line, extend the line. When a ship sinks, its cells are worked out from the
// line of hits ending at the last shot.

import { GRID, CELLS, SHIPS, cellAt, cellIndex, randomInt } from './rules.js';

/** @typedef {{ x: number, y: number }} Cell */

const DIRECTIONS = [
	[1, 0],
	[-1, 0],
	[0, 1],
	[0, -1]
];

/**
 * @param {{ shots?: ('hit'|'miss'|null)[], active?: number[] }} [saved] state from save()
 */
export function createComputer(saved) {
	/** @type {('hit'|'miss'|null)[]} what each of its shots found (null: not shot), JSON-safe */
	const shots = saved?.shots ? [...saved.shots] : new Array(CELLS).fill(null);

	/** Hit cells of ships not sunk yet. */
	let active = saved?.active ? [...saved.active] : [];

	/**
	 * @param {number} x
	 * @param {number} y
	 */
	function open(x, y) {
		return x >= 1 && x <= GRID && y >= 1 && y <= GRID && shots[cellIndex(x, y)] === null;
	}

	/** @param {number} i */
	function isActive(i) {
		return active.includes(i);
	}

	/** @returns {number[]} */
	function targetCandidates() {
		/** @type {number[]} */
		const lineEnds = [];
		/** @type {number[]} */
		const neighbours = [];

		for (const i of active) {
			const { x, y } = cellAt(i);
			for (const [dx, dy] of DIRECTIONS) {
				// A hit beside this one, in this direction: extend past the line.
				const nx = x + dx;
				const ny = y + dy;
				if (nx >= 1 && nx <= GRID && ny >= 1 && ny <= GRID && isActive(cellIndex(nx, ny))) {
					let ex = nx;
					let ey = ny;
					while (ex >= 1 && ex <= GRID && ey >= 1 && ey <= GRID && isActive(cellIndex(ex, ey))) {
						ex += dx;
						ey += dy;
					}
					if (open(ex, ey)) lineEnds.push(cellIndex(ex, ey));
				} else if (open(nx, ny)) {
					neighbours.push(cellIndex(nx, ny));
				}
			}
		}

		return lineEnds.length ? lineEnds : neighbours;
	}

	function huntCandidates() {
		const all = [];
		const parity = [];
		for (let i = 0; i < CELLS; i++) {
			if (shots[i] !== null) continue;
			all.push(i);
			const { x, y } = cellAt(i);
			if ((x + y) % 2 === 0) parity.push(i);
		}
		return parity.length ? parity : all;
	}

	return {
		/** @returns {Cell} */
		nextShot() {
			const targets = targetCandidates();
			const pool = targets.length ? targets : huntCandidates();
			return cellAt(pool[randomInt(pool.length)]);
		},

		/**
		 * @param {number} x
		 * @param {number} y
		 * @param {boolean} hit
		 * @param {string | null} sunk name of the ship sunk by this shot
		 */
		record(x, y, hit, sunk) {
			const i = cellIndex(x, y);
			shots[i] = hit ? 'hit' : 'miss';
			if (!hit) return;

			active.push(i);
			if (!sunk) return;

			const length = SHIPS.find((s) => s.name === sunk)?.length ?? 1;

			// The sunk ship is a line of `length` hits ending here. Prefer a
			// direction where the line is exactly that long.
			/** @type {number[] | null} */
			let best = null;
			for (const [dx, dy] of DIRECTIONS) {
				const line = [];
				let cx = x;
				let cy = y;
				while (cx >= 1 && cx <= GRID && cy >= 1 && cy <= GRID && isActive(cellIndex(cx, cy))) {
					line.push(cellIndex(cx, cy));
					cx += dx;
					cy += dy;
				}
				if (line.length === length) {
					best = line;
					break;
				}
				if (line.length > length && !best) best = line.slice(0, length);
			}

			const sunkCells = best ?? [i];
			active = active.filter((c) => !sunkCells.includes(c));
		},

		save() {
			return { shots: [...shots], active: [...active] };
		}
	};
}
