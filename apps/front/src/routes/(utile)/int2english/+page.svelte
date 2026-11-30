<script>
	import Header from '#lib/components/Header.svelte';
	import { notifier } from '#lib/notifications/index.js';
	import { copy } from 'svelte-copy';

	let input = $state('');
	let output = $state('');

	// function to decode base64 strings
	function int2english() {
		output = numberToWords(parseInt(input));
	}

	const belowTwenty = [
		'',
		'One',
		'Two',
		'Three',
		'Four',
		'Five',
		'Six',
		'Seven',
		'Eight',
		'Nine',
		'Ten',
		'Eleven',
		'Twelve',
		'Thirteen',
		'Fourteen',
		'Fifteen',
		'Sixteen',
		'Seventeen',
		'Eighteen',
		'Nineteen'
	];
	const tens = [
		'',
		'',
		'Twenty',
		'Thirty',
		'Forty',
		'Fifty',
		'Sixty',
		'Seventy',
		'Eighty',
		'Ninety'
	];
	const thousands = [
		'',
		'Thousand',
		'Million',
		'Billion',
		'Trillion',
		'Quadrillion',
		'Quintillion'
	];

	/**
	 * @param {number} num
	 */
	function numberToWords(num) {
		if (num === 0) return 'Zero';

		let word = '';
		let i = 0;

		while (num > 0) {
			if (num % 1000 !== 0) {
				word = helper(num % 1000) + thousands[i] + ' ' + word;
			}
			num = Math.floor(num / 1000);
			i++;
		}

		return word.trim();
	}

	/**
	 * @param {number} num
	 * @returns {string}
	 */
	function helper(num) {
		if (num === 0) {
			return '';
		} else if (num < 20) {
			return belowTwenty[num] + ' ';
		} else if (num < 100) {
			return tens[Math.floor(num / 10)] + (num % 10 !== 0 ? '-' : '') + belowTwenty[num % 10] + ' ';
		} else {
			return belowTwenty[Math.floor(num / 100)] + ' Hundred ' + helper(num % 100);
		}
	}

	const copied = () => {
		notifier.success('String copied to clipboard!');
	};
</script>

<Header title="Int2English" subtitle="Write an integer in English words." />

<form
	class="flex max-w-xl flex-wrap items-end gap-2"
	onsubmit={(event) => {
		event.preventDefault();
		int2english();
	}}
>
	<label class="w-full sm:flex-1">
		<span class="mb-1 block text-sm text-base-content/75">Integer</span>
		<input
			type="number"
			max={Number.MAX_SAFE_INTEGER}
			bind:value={input}
			class="input w-full font-mono"
		/>
	</label>
	<button type="submit" class="btn btn-primary">To English</button>
</form>

{#if output}
	<section class="mt-6" aria-live="polite">
		<h2 class="font-mono text-sm font-semibold text-base-content/75">Result</h2>
		<output
			class="mt-2 block rounded-box border border-base-300 bg-base-200 p-4 font-mono break-all"
		>
			{output}
		</output>
		<button class="btn btn-outline btn-sm mt-3" use:copy={{ text: output, onCopy: () => copied() }}>
			Copy
		</button>
	</section>
{/if}
