<script>
	import { notifier } from '#lib/notifications/index.js';
	import { API_URL } from '#lib/Env.js';

	async function roll(/** @type {string} */ faces) {
		const res = await fetch(API_URL + '/d' + faces, {
			method: 'GET'
		});

		let result = await res.text();

		navigator.clipboard.writeText(result).then(
			() => notifier.success('Result copied to clipboard!'),
			() => {}
		);

		return result;
	}

	let { faces } = $props();
	/**
	 * @type {Promise<string> | undefined}
	 */
	let die = $state();
</script>

<td class="font-mono text-lg" aria-live="polite">
	{#if die}
		{#await die}
			…
		{:then data}
			{data}
		{:catch error}
			Failed: {error.message}
		{/await}
	{/if}
</td>

<td class="text-right">
	<button class="btn btn-primary btn-sm" onclick={() => (die = roll(faces))}>Roll</button>
</td>
