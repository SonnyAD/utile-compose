<script>
	// One 10×10 board. Cells are buttons (keyboard: arrow keys, Enter); ships and
	// shot marks are drawn in an SVG under them.
	import { GRID, CELLS, cellAt, cellName, placementCells, shipById } from './rules.js';

	/** @typedef {import('./rules.js').Placement} Placement */
	/** @typedef {null | 'hit' | 'miss' | 'pending'} Mark */

	/**
	 * @type {{
	 *   label: string,
	 *   ships?: Placement[],
	 *   marks?: Mark[],
	 *   selected?: number | null,
	 *   active?: (index: number) => boolean,
	 *   onCell?: (x: number, y: number) => void
	 * }}
	 */
	let { label, ships = [], marks = [], selected = null, active = () => false, onCell } = $props();

	const ROWS = 'ABCDEFGHIJ';
	const COLUMNS = Array.from({ length: GRID }, (_, k) => k + 1);
	const indexes = Array.from({ length: CELLS }, (_, i) => i);

	/** @type {HTMLButtonElement[]} */
	const buttons = [];
	let focusIndex = $state(0);

	/** Ship id on each cell, from the placements. */
	const shipAt = $derived.by(() => {
		/** @type {(number | 0)[]} */
		const board = new Array(CELLS).fill(0);
		for (const p of ships) for (const i of placementCells(p) ?? []) board[i] = p.id;
		return board;
	});

	/** @param {number} i */
	function describe(i) {
		const { x, y } = cellAt(i);
		const parts = [cellName(x, y)];
		const ship = shipById(shipAt[i]);
		if (ship) parts.push(ship.name);
		const mark = marks[i];
		if (mark === 'hit') parts.push('hit');
		else if (mark === 'miss') parts.push('miss');
		else if (mark === 'pending') parts.push('shot fired');
		return parts.join(', ');
	}

	/**
	 * @param {KeyboardEvent} event
	 * @param {number} i
	 */
	function onKeydown(event, i) {
		const { x, y } = cellAt(i);
		/** @type {Record<string, [number, number]>} */
		const moves = {
			ArrowLeft: [Math.max(1, x - 1), y],
			ArrowRight: [Math.min(GRID, x + 1), y],
			ArrowUp: [x, Math.max(1, y - 1)],
			ArrowDown: [x, Math.min(GRID, y + 1)],
			Home: [1, y],
			End: [GRID, y]
		};
		const move = moves[event.key];
		if (!move) return;
		event.preventDefault();
		focusIndex = move[0] - 1 + (move[1] - 1) * GRID;
		buttons[focusIndex]?.focus();
	}

	/** @param {number} i */
	function click(i) {
		focusIndex = i;
		if (!active(i)) return;
		const { x, y } = cellAt(i);
		onCell?.(x, y);
	}
</script>

<div class="board" role="group" aria-label={label}>
	<span aria-hidden="true"></span>
	{#each COLUMNS as column (column)}
		<span class="head" aria-hidden="true">{column}</span>
	{/each}
	{#each ROWS as row, k (k)}
		<span class="head" style:grid-area="{k + 2} / 1" aria-hidden="true">{row}</span>
	{/each}

	<svg class="sea" viewBox="0 0 {GRID} {GRID}" aria-hidden="true">
		{#each ships as p (p.id)}
			{@const ship = shipById(p.id)}
			{#if ship}
				<g
					transform="translate({p.x - 1 + (p.vertical ? 1 : 0)} {p.y - 1}) rotate({p.vertical
						? 90
						: 0})"
				>
					<image
						href="/{ship.name}.svg"
						width={ship.length}
						height="1"
						preserveAspectRatio="none"
					/>
					{#if selected === p.id}
						<rect class="selected" width={ship.length} height="1" rx="0.15" />
					{/if}
				</g>
			{/if}
		{/each}
		{#each marks as mark, i (i)}
			{@const { x, y } = cellAt(i)}
			{#if mark === 'hit'}
				<g class="hit" transform="translate({x - 0.5} {y - 0.5})">
					<circle r="0.32" />
					<path d="M-0.2 -0.2 L0.2 0.2 M0.2 -0.2 L-0.2 0.2" />
				</g>
			{:else if mark === 'miss'}
				<circle class="miss" cx={x - 0.5} cy={y - 0.5} r="0.12" />
			{:else if mark === 'pending'}
				<circle class="pending" cx={x - 0.5} cy={y - 0.5} r="0.25" />
			{/if}
		{/each}
	</svg>

	{#each indexes as i (i)}
		{@const { x, y } = cellAt(i)}
		<button
			bind:this={buttons[i]}
			type="button"
			class="cell"
			class:active={active(i)}
			style:grid-area="{y + 1} / {x + 1}"
			tabindex={i === focusIndex ? 0 : -1}
			aria-label={describe(i)}
			aria-disabled={!active(i)}
			onclick={() => click(i)}
			onkeydown={(e) => onKeydown(e, i)}
		></button>
	{/each}
</div>

<style>
	.board {
		--sea: #dce9f5;
		--line: color-mix(in oklab, var(--color-base-content) 18%, transparent);
		display: grid;
		grid-template-columns: 1.25rem repeat(10, minmax(0, 1fr));
		grid-template-rows: 1.25rem repeat(10, minmax(0, 1fr));
		aspect-ratio: 1;
		width: 100%;
		max-width: 28rem;
		font-family: var(--font-mono);
		user-select: none;
	}

	@media (prefers-color-scheme: dark) {
		.board {
			--sea: #1c2a38;
		}
	}

	.head {
		display: grid;
		place-items: center;
		font-size: 0.7rem;
		color: color-mix(in oklab, var(--color-base-content) 75%, transparent);
	}

	.sea {
		grid-area: 2 / 2 / span 10 / span 10;
		width: 100%;
		height: 100%;
		background: var(--sea);
		border: 1px solid var(--line);
	}

	.cell {
		position: relative;
		border-right: 1px solid var(--line);
		border-bottom: 1px solid var(--line);
		background: transparent;
		cursor: default;
	}

	.cell.active {
		cursor: pointer;
	}

	.cell.active:hover {
		background: color-mix(in oklab, var(--color-primary) 25%, transparent);
	}

	.cell:focus-visible {
		outline: 2px solid var(--color-primary);
		outline-offset: -2px;
		z-index: 1;
	}

	.selected {
		fill: none;
		stroke: var(--color-primary);
		stroke-width: 0.08;
	}

	.hit circle {
		fill: var(--color-primary);
	}

	.hit path {
		stroke: var(--color-primary-content);
		stroke-width: 0.09;
		stroke-linecap: round;
	}

	.miss {
		fill: color-mix(in oklab, var(--color-base-content) 55%, transparent);
	}

	.pending {
		fill: none;
		stroke: var(--color-warning);
		stroke-width: 0.08;
		animation: pulse 1s ease-in-out infinite;
	}

	@keyframes pulse {
		50% {
			opacity: 0.3;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.pending {
			animation: none;
		}
	}
</style>
