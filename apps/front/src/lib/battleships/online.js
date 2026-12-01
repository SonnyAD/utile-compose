// Connection to the Battleships referee (docs/battleships-protocol.md).
// Reconnects on its own and says hello again, so the server restores the match.

import { API_URL, DEBUG } from '#lib/Env.js';
import { getPlayerId } from './playerId.js';

const WS_URL = API_URL.replace(/^http:/, 'ws:').replace(/^https:/, 'wss:') + '/battleships/v2/ws';

/**
 * @param {{ onMessage: (message: any) => void, onStatus: (online: boolean) => void }} handlers
 */
export function connect({ onMessage, onStatus }) {
	/** @type {WebSocket | undefined} */
	let socket;
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let timer;
	let closed = false;
	let delay = 1000;

	function open() {
		socket = new WebSocket(WS_URL);

		socket.onopen = () => {
			delay = 1000;
			onStatus(true);
			send({ t: 'hello', player: getPlayerId() });
		};

		socket.onmessage = (event) => {
			let message;
			try {
				message = JSON.parse(event.data);
			} catch {
				return;
			}
			if (DEBUG) console.debug('battleships ←', message);
			onMessage(message);
		};

		socket.onclose = () => {
			onStatus(false);
			if (closed) return;
			timer = setTimeout(open, delay);
			delay = Math.min(delay * 2, 10000);
		};
	}

	/** @param {object} message */
	function send(message) {
		if (socket?.readyState !== WebSocket.OPEN) return false;
		if (DEBUG) console.debug('battleships →', message);
		socket.send(JSON.stringify(message));
		return true;
	}

	open();

	return {
		send,
		close() {
			closed = true;
			clearTimeout(timer);
			socket?.close();
		}
	};
}
