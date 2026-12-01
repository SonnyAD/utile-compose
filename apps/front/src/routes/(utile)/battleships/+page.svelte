<script>
	import Header from '#lib/components/Header.svelte';
	import Board from '#lib/battleships/Board.svelte';
	import {
		CELLS,
		FLEET_SIZE,
		boardOf,
		cellIndex,
		cellName,
		placementsFromBoard,
		randomFleet,
		randomInt,
		shipById
	} from '#lib/battleships/rules.js';
	import { commitBoard } from '#lib/battleships/commitment.js';
	import { createComputer } from '#lib/battleships/computer.js';
	import { connect } from '#lib/battleships/online.js';
	import { settings } from '#lib/battleships/playerSettings.js';
	import { API_URL, DEBUG } from '#lib/Env.js';
	import { notifier } from '#lib/notifications/index.js';
	import { page } from '$app/state';
	import { replaceState } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';

	/** @typedef {import('#lib/battleships/rules.js').Placement} Placement */

	const STORAGE_KEY = 'battleships';
	const COMPUTER_DELAY = 700;
	const EMOJIS = ['😜', '🫡', '😵', '🤯', '🫣', '🛟'];

	function freshGame() {
		return {
			/** @type {null | 'computer' | 'online'} */
			mode: null,
			/** @type {'lobby' | 'waiting' | 'placing' | 'battle' | 'reveal' | 'over'} */
			phase: 'lobby',
			/** @type {Placement[]} */
			placements: randomFleet(),
			/** @type {string[] | null} salts of my sealed board (online) */
			salts: null,
			committed: false,
			/** @type {string | null} */
			matchId: null,
			private: false,
			opponentJoined: false,
			opponentReady: false,
			opponentOnline: true,
			/** The server has the match but this browser lost its sealed board. */
			orphan: false,
			yourTurn: false,
			awaiting: false,
			/** @type {(null | 'hit' | 'miss' | 'pending')[]} my shots on the opponent */
			targetMarks: new Array(CELLS).fill(null),
			/** @type {(null | 'hit' | 'miss')[]} the opponent's shots on me */
			homeMarks: new Array(CELLS).fill(null),
			/** @type {string[]} */
			sunkByMe: [],
			/** @type {string[]} */
			sunkByThem: [],
			/** @type {string[]} newest first */
			log: [],
			/** @type {null | { winner: 'you' | 'opponent' | 'nobody', reason: string }} */
			result: null,
			/** @type {Placement[]} */
			opponentShips: [],
			/** @type {null | { placements: Placement[], ai: any }} */
			computer: null
		};
	}

	function load() {
		try {
			localStorage.removeItem('gameState'); // the v1 game
			const saved = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? 'null');
			if (saved && Array.isArray(saved.placements)) return { ...freshGame(), ...saved };
		} catch {
			// No storage, or a broken save: start over.
		}
		return freshGame();
	}

	let game = $state(freshGame());
	let loaded = $state(false);
	let connected = $state(false);
	let replaced = $state(false);
	/** @type {number | null} */
	let selected = $state(null);
	/** @type {Promise<any> | undefined} */
	let stats = $state();
	/** @type {string | null} an invite to join once connected */
	let invite = null;
	/** @type {ReturnType<typeof connect> | undefined} */
	let server;
	/** @type {ReturnType<typeof createComputer> | undefined} */
	let ai;
	/** @type {ReturnType<typeof setTimeout> | undefined} */
	let computerTimer;

	$effect(() => {
		const snapshot = JSON.stringify($state.snapshot(game));
		if (!loaded) return;
		try {
			localStorage.setItem(STORAGE_KEY, snapshot);
		} catch {
			// Private mode or full storage: the game still works, without resuming.
		}
	});

	onMount(() => {
		game = load();
		loaded = true;

		if (game.mode === 'computer' && game.computer) {
			ai = createComputer(game.computer.ai);
			if (game.phase === 'battle' && !game.yourTurn)
				computerTimer = setTimeout(computerFire, COMPUTER_DELAY);
		}

		// Read the invite, then drop it from the address bar so a reload does not reuse it.
		invite = page.url.searchParams.get('match');
		if (invite) replaceState(resolve('/(utile)/battleships'), {});

		server = connect({
			onMessage,
			onStatus: (online) => (connected = online)
		});

		stats = getStats();
		const statsTimer = setInterval(() => {
			if (game.phase === 'lobby') stats = getStats();
		}, 10000);

		return () => {
			clearInterval(statsTimer);
			clearTimeout(computerTimer);
			server?.close();
		};
	});

	async function getStats() {
		const res = await fetch(API_URL + '/battleships/stats', {
			headers: { Accept: 'application/json' }
		});
		return res.json();
	}

	/** @param {string} line */
	function log(line) {
		game.log = [line, ...game.log].slice(0, 30);
	}

	const myBoard = $derived(boardOf(game.placements));
	const hitsOnMe = $derived(game.homeMarks.filter((m) => m === 'hit').length);
	const hitsByMe = $derived(game.targetMarks.filter((m) => m === 'hit').length);
	const inMatch = $derived(game.phase !== 'lobby' && game.phase !== 'over');
	const canPlace = $derived(
		!game.committed &&
			(game.phase === 'placing' || (game.phase === 'waiting' && game.matchId !== null))
	);

	// ---- Placing ----------------------------------------------------------

	/** @param {Placement} placement */
	function fits(placement) {
		const others = game.placements.filter((p) => p.id !== placement.id);
		return boardOf([...others, placement]) !== null;
	}

	/** @param {Placement} placement */
	function setPlacement(placement) {
		game.placements = game.placements.map((p) => (p.id === placement.id ? placement : p));
	}

	/**
	 * Tap a ship to pick it, then tap the cell where its bow goes.
	 * @param {number} x
	 * @param {number} y
	 */
	function placeAt(x, y) {
		const here = myBoard?.[cellIndex(x, y)] ?? 0;
		if (here !== 0) {
			selected = here === selected ? null : here;
			return;
		}
		if (selected === null) return;

		const current = game.placements.find((p) => p.id === selected);
		const ship = shipById(selected);
		if (!current || !ship) return;

		// Keep the ship inside the grid when the bow is too close to the edge.
		const limit = 10 - ship.length + 1;
		const moved = {
			...current,
			x: current.vertical ? x : Math.min(x, limit),
			y: current.vertical ? Math.min(y, limit) : y
		};
		if (fits(moved)) {
			setPlacement(moved);
			selected = null;
		} else {
			notifier.warning(`The ${ship.name} does not fit there.`, 3000);
		}
	}

	function rotate() {
		const current = game.placements.find((p) => p.id === selected);
		const ship = selected === null ? undefined : shipById(selected);
		if (!current || !ship) return;

		const limit = 10 - ship.length + 1;
		const vertical = !current.vertical;
		const rotated = {
			...current,
			vertical,
			x: vertical ? current.x : Math.min(current.x, limit),
			y: vertical ? Math.min(current.y, limit) : current.y
		};
		if (fits(rotated)) setPlacement(rotated);
		else notifier.warning(`The ${ship.name} cannot turn here.`, 3000);
	}

	function shuffle() {
		game.placements = randomFleet();
		selected = null;
	}

	// ---- Starting ---------------------------------------------------------

	function backToMenu() {
		clearTimeout(computerTimer);
		const placements = game.placements;
		game = freshGame();
		game.placements = placements;
		selected = null;
		stats = getStats();
	}

	function playComputer() {
		backToMenu();
		game.mode = 'computer';
		game.phase = 'placing';
	}

	function playOnline() {
		backToMenu();
		game.mode = 'online';
		game.phase = 'waiting';
		server?.send({ t: 'join' });
	}

	function inviteFriend() {
		backToMenu();
		game.mode = 'online';
		game.phase = 'waiting';
		server?.send({ t: 'create', private: true });
	}

	async function ready() {
		selected = null;

		if (game.mode === 'computer') {
			const placements = randomFleet();
			ai = createComputer();
			game.computer = { placements, ai: ai.save() };
			game.phase = 'battle';
			game.yourTurn = randomInt(2) === 0;
			log(
				game.yourTurn
					? 'Battle stations! You fire first.'
					: 'Battle stations! The computer fires first.'
			);
			if (!game.yourTurn) computerTimer = setTimeout(computerFire, COMPUTER_DELAY);
			return;
		}

		if (!myBoard || !game.opponentJoined) return;
		const { salts, commitments } = await commitBoard(myBoard);
		game.salts = salts;
		game.committed = true;
		server?.send({ t: 'commit', cells: commitments });
		log('Fleet sealed: 100 commitments sent.');
	}

	function giveUp() {
		if (game.mode === 'computer') {
			clearTimeout(computerTimer);
			finish('opponent', 'gaveup', game.computer?.placements ?? []);
			return;
		}
		if (game.phase === 'waiting') {
			server?.send({ t: 'leave' });
			backToMenu();
			return;
		}
		server?.send({ t: 'giveup' });
		if (game.orphan) backToMenu();
	}

	/**
	 * @param {'you' | 'opponent' | 'nobody'} winner
	 * @param {string} reason
	 * @param {Placement[]} opponentShips
	 */
	function finish(winner, reason, opponentShips) {
		game.phase = 'over';
		game.result = { winner, reason };
		game.opponentShips = opponentShips;
		game.yourTurn = false;
		game.awaiting = false;
		game.matchId = null;
		game.salts = null;
		log(resultText(winner, reason));
	}

	// ---- Battle -----------------------------------------------------------

	/**
	 * Marks a shot on a board and returns the ship it sank, if any.
	 * @param {(null | 'hit' | 'miss' | 'pending')[]} marks
	 * @param {number[]} board the defender's board
	 * @param {number} i
	 */
	function markShot(marks, board, i) {
		const id = board[i];
		marks[i] = id ? 'hit' : 'miss';
		if (!id) return null;
		const sunk = board.every((v, k) => v !== id || marks[k] === 'hit');
		return sunk ? (shipById(id)?.name ?? null) : null;
	}

	/**
	 * @param {number} x
	 * @param {number} y
	 */
	function fire(x, y) {
		const i = cellIndex(x, y);
		if (game.phase !== 'battle' || !game.yourTurn || game.awaiting || game.targetMarks[i]) return;

		if (game.mode === 'online') {
			game.awaiting = true;
			game.targetMarks[i] = 'pending';
			server?.send({ t: 'shoot', x, y });
			return;
		}

		const board = boardOf(game.computer?.placements ?? []);
		if (!board) return;
		const sunk = markShot(game.targetMarks, board, i);
		logShot('you', x, y, board[i] !== 0, sunk);

		if (game.targetMarks.filter((m) => m === 'hit').length === FLEET_SIZE) {
			finish('you', 'sunk', game.computer?.placements ?? []);
			return;
		}
		game.yourTurn = false;
		computerTimer = setTimeout(computerFire, COMPUTER_DELAY);
	}

	function computerFire() {
		if (game.mode !== 'computer' || game.phase !== 'battle' || !ai || !myBoard) return;

		const { x, y } = ai.nextShot();
		const i = cellIndex(x, y);
		const sunk = markShot(game.homeMarks, myBoard, i);
		ai.record(x, y, myBoard[i] !== 0, sunk);
		if (game.computer) game.computer.ai = ai.save();
		logShot('opponent', x, y, myBoard[i] !== 0, sunk);

		if (game.homeMarks.filter((m) => m === 'hit').length === FLEET_SIZE) {
			finish('opponent', 'sunk', game.computer?.placements ?? []);
			return;
		}
		game.yourTurn = true;
	}

	/**
	 * @param {'you' | 'opponent'} shooter
	 * @param {number} x
	 * @param {number} y
	 * @param {boolean} hit
	 * @param {string | null} sunk
	 */
	function logShot(shooter, x, y, hit, sunk) {
		const who = shooter === 'you' ? 'You' : game.mode === 'computer' ? 'Computer' : 'Opponent';
		const outcome = sunk ? `hit, ${sunk} sunk!` : hit ? 'hit' : 'miss';
		log(`${who} → ${cellName(x, y)}: ${outcome}`);
		if (sunk) (shooter === 'you' ? game.sunkByMe : game.sunkByThem).push(sunk);
	}

	// ---- Online -----------------------------------------------------------

	/** @param {any} m */
	function onMessage(m) {
		switch (m.t) {
			case 'welcome':
				return welcome(m.match);
			case 'created':
				game.mode = 'online';
				game.phase = 'waiting';
				game.matchId = m.match;
				game.private = m.private;
				return;
			case 'opponent':
				if (m.match) game.matchId = m.match;
				return opponentStatus(m.status);
			case 'battle':
				game.phase = 'battle';
				game.yourTurn = m.yourTurn;
				log(
					m.yourTurn
						? 'Battle stations! You fire first.'
						: 'Battle stations! Your opponent fires first.'
				);
				return;
			case 'incoming':
				return answerShot(m.x, m.y);
			case 'result':
				return onResult(m);
			case 'turn':
				game.yourTurn = m.yourTurn;
				if (m.yourTurn) game.awaiting = false;
				return;
			case 'reveal':
				return revealBoard();
			case 'over':
				return finish(
					m.winner,
					m.reason,
					m.opponentBoard ? placementsFromBoard(m.opponentBoard) : []
				);
			case 'emoji':
				if (!$settings.opponentMuted && EMOJIS.includes(m.emoji))
					notifier.info(`Opponent: ${m.emoji}`, 4000);
				return;
			case 'error':
				return onError(m.code);
		}
	}

	/** @param {any} match */
	function welcome(match) {
		if (!match) {
			if (game.mode === 'online' && inMatch) {
				notifier.warning('Your online match ended while you were away.', 6000);
				backToMenu();
			}
			if (invite) {
				const id = invite;
				invite = null;
				backToMenu();
				game.mode = 'online';
				game.phase = 'waiting';
				server?.send({ t: 'join', match: id });
			}
			return;
		}

		if (invite) {
			invite = null;
			notifier.warning('Finish or give up your current match before joining another one.', 6000);
		}

		if (game.mode !== 'online' || game.matchId !== match.id) {
			const placements = game.placements;
			game = freshGame();
			game.placements = placements;
			game.mode = 'online';
			game.matchId = match.id;
		}

		game.private = match.private;
		game.phase = match.phase;
		game.opponentJoined = match.phase !== 'waiting';
		game.opponentReady = match.opponentCommitted;
		game.opponentOnline = match.opponentOnline;
		game.yourTurn = match.yourTurn;
		game.committed = match.youCommitted;
		game.orphan = match.youCommitted && !game.salts;

		game.sunkByMe = [];
		game.sunkByThem = [];
		for (const shot of match.shots) {
			const mine = shot.shooter === 'you';
			(mine ? game.targetMarks : game.homeMarks)[cellIndex(shot.x, shot.y)] = shot.hit
				? 'hit'
				: 'miss';
			if (shot.sunk) (mine ? game.sunkByMe : game.sunkByThem).push(shot.sunk);
		}
		game.awaiting = game.targetMarks.includes('pending');
	}

	/** @param {string} status */
	function opponentStatus(status) {
		if (status === 'joined') {
			game.opponentJoined = true;
			game.opponentOnline = true;
			if (game.phase === 'waiting') game.phase = 'placing';
			log('An opponent joined. Place your fleet, then press Ready.');
		} else if (status === 'ready') {
			game.opponentReady = true;
			log('Your opponent sealed their fleet.');
		} else if (status === 'offline') {
			game.opponentOnline = false;
			log('Your opponent went offline. They have 30 seconds to come back.');
		} else if (status === 'online') {
			game.opponentOnline = true;
			log('Your opponent is back.');
		}
	}

	/**
	 * @param {number} x
	 * @param {number} y
	 */
	function answerShot(x, y) {
		const i = cellIndex(x, y);
		if (!myBoard || !game.salts) return;
		server?.send({ t: 'open', x, y, value: myBoard[i], salt: game.salts[i] });
	}

	/** @param {any} m */
	function onResult(m) {
		const i = cellIndex(m.x, m.y);
		if (m.shooter === 'you') {
			game.targetMarks[i] = m.hit ? 'hit' : 'miss';
			game.awaiting = false;
		} else {
			game.homeMarks[i] = m.hit ? 'hit' : 'miss';
		}
		logShot(m.shooter, m.x, m.y, m.hit, m.sunk);
	}

	function revealBoard() {
		if (!myBoard || !game.salts) return;
		const salts = game.salts;
		game.phase = 'reveal';
		server?.send({ t: 'reveal', cells: myBoard.map((value, i) => ({ value, salt: salts[i] })) });
	}

	/** @param {string} code */
	function onError(code) {
		switch (code) {
			case 'no_public_match':
				// Nobody is waiting: open a public match and wait for someone.
				server?.send({ t: 'create', private: false });
				return;
			case 'match_not_found':
				notifier.warning(
					'This invite link is no longer valid: the match started or was cancelled.',
					6000
				);
				return backToMenu();
			case 'own_match':
				notifier.info('That is your own invite link: send it to a friend.', 6000);
				return;
			case 'replaced':
				replaced = true;
				server?.close();
				return;
			default:
				if (DEBUG) console.warn('battleships: refused', code);
		}
	}

	/** @param {string} emoji */
	function sendEmoji(emoji) {
		server?.send({ t: 'emoji', emoji });
	}

	const inviteLink = $derived(
		game.matchId ? `${page.url.origin}/battleships?match=${game.matchId}` : ''
	);

	async function copyInvite() {
		try {
			await navigator.clipboard.writeText(inviteLink);
			notifier.success('Invite link copied.', 3000);
		} catch {
			notifier.warning('Copy failed: select the link and copy it.', 4000);
		}
	}

	// ---- Text -------------------------------------------------------------

	/**
	 * @param {'you' | 'opponent' | 'nobody'} winner
	 * @param {string} reason
	 */
	function resultText(winner, reason) {
		if (winner === 'nobody') return 'No winner: neither side passed the checks.';
		const won = winner === 'you';
		switch (reason) {
			case 'sunk':
				return won ? 'Victory! The enemy fleet is sunk.' : 'Defeat. Your fleet is sunk.';
			case 'gaveup':
				return won ? 'Victory: your opponent gave up.' : 'You gave up.';
			case 'cheating':
				return won
					? 'Victory: your opponent’s answers did not match their sealed fleet.'
					: 'Defeat: your answers did not match your sealed fleet.';
			case 'timeout':
				return won
					? 'Victory: your opponent stopped answering.'
					: 'Defeat: your browser did not answer in time.';
			case 'forfeit':
				return won ? 'Victory: your opponent left.' : 'Defeat: you were away too long.';
		}
		return won ? 'Victory!' : 'Defeat.';
	}

	const status = $derived.by(() => {
		if (replaced) return 'Battleships is open in another tab. Reload this page to play here.';
		if (game.orphan)
			return 'This match was started in another browser, which holds your sealed fleet.';
		switch (game.phase) {
			case 'lobby':
				return 'Choose your opponent.';
			case 'waiting':
				if (!game.matchId) return 'Looking for an opponent…';
				return game.private
					? 'Send this link to a friend. The match starts when they open it.'
					: 'Waiting for an opponent to join. Place your fleet meanwhile.';
			case 'placing':
				if (game.committed) return 'Fleet sealed. Waiting for your opponent…';
				return game.opponentReady
					? 'Your opponent is ready. Place your fleet, then press Ready.'
					: 'Place your fleet, then press Ready.';
			case 'battle':
				if (game.awaiting) return 'Firing…';
				if (game.yourTurn) return 'Your turn: pick a cell in enemy waters.';
				return game.mode === 'computer' ? 'The computer is aiming…' : 'Your opponent is aiming…';
			case 'reveal':
				return 'Both fleets are revealed and checked…';
			case 'over':
				return game.result ? resultText(game.result.winner, game.result.reason) : '';
		}
		return '';
	});

	const showTarget = $derived(['battle', 'reveal', 'over'].includes(game.phase));

	/** @param {number} i */
	const canFire = (i) =>
		game.phase === 'battle' &&
		game.yourTurn &&
		!game.awaiting &&
		!game.orphan &&
		game.targetMarks[i] === null;
</script>

<Header
	title="Battleships"
	subtitle="Play the computer or a friend. Online fleets are sealed with SHA-256 commitments."
/>

<div
	class="flex flex-wrap items-center gap-2 rounded-box border border-base-300 bg-base-200 p-3"
	aria-live="polite"
>
	<p class="mr-auto font-mono text-sm">
		<span class="text-primary" aria-hidden="true">&gt;</span>
		{status}
	</p>

	{#if game.mode === 'online' && inMatch && game.opponentJoined}
		<span class="badge badge-sm {game.opponentOnline ? 'badge-success' : 'badge-warning'}">
			{game.opponentOnline ? 'Opponent online' : 'Opponent offline'}
		</span>
	{/if}
	{#if game.mode === 'online' && !connected && !replaced}
		<span class="badge badge-sm badge-warning">
			<span class="loading loading-spinner loading-xs"></span>
			Reconnecting…
		</span>
	{/if}
	{#if inMatch}
		<button class="btn btn-sm btn-outline btn-error" onclick={giveUp}>
			{game.phase === 'waiting' ? 'Cancel' : 'Give up'}
		</button>
	{/if}
	{#if game.phase === 'over'}
		<button class="btn btn-sm btn-primary" onclick={backToMenu}>Play again</button>
	{/if}
</div>

{#if game.phase === 'lobby'}
	<div class="mt-4 grid gap-3 sm:grid-cols-3">
		<button class="choice" onclick={playComputer}>
			<span class="font-mono font-semibold">▶ Play the computer</span>
			<span class="text-sm text-base-content/75">Always available, right in your browser.</span>
		</button>
		<button class="choice" onclick={inviteFriend} disabled={!connected}>
			<span class="font-mono font-semibold">⧉ Invite a friend</span>
			<span class="text-sm text-base-content/75">
				Get a link to send. Only your friend can join.
			</span>
		</button>
		<button class="choice" onclick={playOnline} disabled={!connected}>
			<span class="font-mono font-semibold">⚡ Play online</span>
			<span class="text-sm text-base-content/75">
				Join someone waiting, or wait for the next player.
				{#await stats then data}
					{#if data}({data.onlinePlayers} online, {data.pendingMatches} waiting){/if}
				{:catch}
					<!-- Stats are optional. -->
				{/await}
			</span>
		</button>
	</div>
{/if}

{#if game.phase === 'waiting' && game.private && game.matchId}
	<div class="mt-4 flex flex-wrap items-center gap-2 rounded-box border border-base-300 p-3">
		<label for="invite-link" class="sr-only">Invite link</label>
		<input id="invite-link" class="input input-sm grow font-mono" readonly value={inviteLink} />
		<button class="btn btn-sm btn-primary" onclick={copyInvite}>Copy link</button>
	</div>
{/if}

<div class="mt-4 grid items-start gap-6 lg:grid-cols-2">
	{#if showTarget}
		<section aria-labelledby="target-title">
			<h2 id="target-title" class="mb-2 flex items-center gap-2 font-mono text-sm font-semibold">
				Enemy waters
				<span class="font-normal text-base-content/75">{hitsByMe}/{FLEET_SIZE} hits</span>
			</h2>
			<Board
				label="Enemy waters"
				ships={game.phase === 'over' ? game.opponentShips : []}
				marks={game.targetMarks}
				active={canFire}
				onCell={fire}
			/>
			{#if game.sunkByMe.length}
				<p class="mt-2 text-sm text-base-content/75">Sunk: {game.sunkByMe.join(', ')}</p>
			{/if}
		</section>
	{/if}

	<section aria-labelledby="home-title">
		<h2 id="home-title" class="mb-2 flex items-center gap-2 font-mono text-sm font-semibold">
			Your fleet
			{#if showTarget}
				<span class="font-normal text-base-content/75">{hitsOnMe}/{FLEET_SIZE} hits taken</span>
			{/if}
		</h2>
		<Board
			label="Your fleet"
			ships={game.placements}
			marks={game.homeMarks}
			{selected}
			active={() => canPlace}
			onCell={placeAt}
		/>

		{#if canPlace}
			<p class="mt-2 text-sm text-base-content/75">
				Tap a ship, then the cell for its bow. Rotate turns the selected ship.
			</p>
			<div class="mt-2 flex flex-wrap gap-2">
				<button class="btn btn-sm btn-outline" onclick={rotate} disabled={selected === null}>
					↻ Rotate{selected !== null ? ` ${shipById(selected)?.name}` : ''}
				</button>
				<button class="btn btn-sm btn-outline" onclick={shuffle}>⚄ Shuffle</button>
				<button
					class="btn btn-sm btn-primary ml-auto"
					onclick={ready}
					disabled={game.mode === 'online' && !game.opponentJoined}
				>
					Ready
				</button>
			</div>
		{/if}
	</section>
</div>

{#if game.mode === 'online' && game.opponentJoined && inMatch}
	<div class="mt-4 flex flex-wrap items-center gap-1">
		<span class="mr-1 text-sm text-base-content/75">Send:</span>
		{#each EMOJIS as emoji (emoji)}
			<button
				class="btn btn-ghost btn-sm text-xl"
				onclick={() => sendEmoji(emoji)}
				aria-label="Send {emoji}"
			>
				{emoji}
			</button>
		{/each}
		<button
			class="btn btn-ghost btn-sm ml-auto"
			onclick={() => settings.muteOpponent(!$settings.opponentMuted)}
		>
			{$settings.opponentMuted ? 'Unmute opponent' : 'Mute opponent'}
		</button>
	</div>
{/if}

{#if game.log.length}
	<section aria-labelledby="log-title" class="mt-6">
		<h2 id="log-title" class="mb-2 font-mono text-sm font-semibold">Battle log</h2>
		<!-- Focusable so the keyboard can scroll it. -->
		<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
		<ol
			tabindex="0"
			aria-labelledby="log-title"
			class="max-h-48 overflow-y-auto rounded-box bg-neutral p-3 font-mono text-sm text-neutral-content"
		>
			{#each game.log as line, k (k)}
				<li class:opacity-75={k > 0}>{line}</li>
			{/each}
		</ol>
	</section>
{/if}

<details class="mt-6 text-sm">
	<summary class="cursor-pointer font-mono">How online fleets stay honest</summary>
	<div class="prose prose-sm mt-2 max-w-prose dark:prose-invert">
		<p>
			When you press Ready, your browser seals each of the 100 cells: it sends
			<code>sha256(value:salt)</code>, where the value says water or which ship, and the salt is 32
			random bytes. Your fleet stays in your browser during the battle.
		</p>
		<p>
			When you are shot at, your browser shows that cell's value and salt. The server checks them
			against the seal, then announces hit, miss or sunk. At the end, both fleets are revealed and
			checked as a legal fleet. A mismatch loses the match.
		</p>
		<p>
			Against the computer, everything runs in your browser. The computer plays from hits, misses
			and sunk ships only: it never looks at your fleet.
		</p>
	</div>
</details>

<style>
	.choice {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		padding: 1rem;
		text-align: left;
		border: 1px solid var(--color-base-300);
		border-radius: var(--radius-box);
		background: var(--color-base-100);
		cursor: pointer;
	}

	.choice:hover:not(:disabled) {
		border-color: var(--color-primary);
	}

	.choice:focus-visible {
		outline: 2px solid var(--color-primary);
		outline-offset: 2px;
	}

	.choice:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
</style>
