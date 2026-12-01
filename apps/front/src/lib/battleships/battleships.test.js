import { describe, it, expect } from 'vitest';
import {
	CELLS,
	FLEET_SIZE,
	SHIPS,
	boardOf,
	cellIndex,
	cellName,
	isLegalFleet,
	randomFleet
} from './rules.js';
import { commitment, commitBoard } from './commitment.js';
import { createComputer } from './computer.js';

describe('rules', () => {
	it('names cells row letter then column', () => {
		expect(cellName(7, 2)).toBe('B7');
		expect(cellName(10, 10)).toBe('J10');
	});

	it('refuses ships outside the grid or overlapping', () => {
		expect(boardOf([{ id: 1, x: 7, y: 1, vertical: false }])).toBeNull();
		expect(boardOf([{ id: 1, x: 1, y: 7, vertical: true }])).toBeNull();
		expect(
			boardOf([
				{ id: 1, x: 1, y: 1, vertical: false },
				{ id: 5, x: 3, y: 1, vertical: true }
			])
		).toBeNull();
	});

	it('draws legal random fleets', () => {
		for (let k = 0; k < 200; k++) {
			const fleet = randomFleet();
			expect(isLegalFleet(fleet)).toBe(true);
			expect(boardOf(fleet)?.filter((v) => v !== 0)).toHaveLength(FLEET_SIZE);
		}
	});
});

describe('commitment', () => {
	// The same vector as the API's Test_Commitment.
	it('matches the server', async () => {
		const salt = '00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff';
		expect(await commitment(3, salt)).toBe(
			'7cfff1e5d1e0f21fa44be98f35a90c606186d4632ab8c09154db17114bf16bf1'
		);
	});

	it('uses a fresh 256-bit salt per cell', async () => {
		const { salts, commitments } = await commitBoard(new Array(CELLS).fill(0));
		expect(new Set(salts).size).toBe(CELLS);
		expect(salts.every((s) => /^[0-9a-f]{64}$/.test(s))).toBe(true);
		expect(new Set(commitments).size).toBe(CELLS);
	});
});

describe('computer', () => {
	/** @param {number[]} board */
	function play(board) {
		const computer = createComputer();
		const seen = new Set();
		const hitsByShip = new Map();
		let hits = 0;

		for (let shots = 1; shots <= CELLS; shots++) {
			const { x, y } = computer.nextShot();
			const i = cellIndex(x, y);
			expect(seen.has(i)).toBe(false);
			seen.add(i);

			const id = board[i];
			let sunk = null;
			if (id) {
				hits++;
				hitsByShip.set(id, (hitsByShip.get(id) ?? 0) + 1);
				const ship = SHIPS.find((s) => s.id === id);
				if (ship && hitsByShip.get(id) === ship.length) sunk = ship.name;
			}
			computer.record(x, y, id !== 0, sunk);

			if (hits === FLEET_SIZE) return shots;
		}
		throw new Error('the computer never sank the fleet');
	}

	it('sinks any fleet without repeating a shot, well before random play', () => {
		const games = 300;
		let total = 0;
		for (let k = 0; k < games; k++) {
			const board = boardOf(randomFleet());
			if (!board) throw new Error('illegal fleet');
			total += play(board);
		}
		// Random firing needs about 96 shots; this strategy averages about 52.
		expect(total / games).toBeLessThan(60);
	});

	it('resumes from a saved state', () => {
		const computer = createComputer();
		computer.record(5, 5, true, null);
		const resumed = createComputer(JSON.parse(JSON.stringify(computer.save())));
		const { x, y } = resumed.nextShot();
		expect(Math.abs(x - 5) + Math.abs(y - 5)).toBe(1);
	});
});
