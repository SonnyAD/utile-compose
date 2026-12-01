// Commitments as described in docs/battleships-protocol.md:
// hex(sha256(utf8("<value>:<salt>"))), with a 32-byte random salt in hex.

/** @param {Uint8Array} bytes */
function toHex(bytes) {
	return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
}

export function randomSalt() {
	return toHex(crypto.getRandomValues(new Uint8Array(32)));
}

/**
 * @param {number} value 0 for water, otherwise the ship id
 * @param {string} salt
 */
export async function commitment(value, salt) {
	const data = new TextEncoder().encode(`${value}:${salt}`);
	return toHex(new Uint8Array(await crypto.subtle.digest('SHA-256', data)));
}

/**
 * Salts and commitments for a whole board.
 * @param {number[]} board
 */
export async function commitBoard(board) {
	const salts = board.map(() => randomSalt());
	const commitments = await Promise.all(board.map((value, i) => commitment(value, salts[i])));
	return { salts, commitments };
}
