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

<div class="w3-col w3-third w3-center">
	{#if die}
		{#await die}
			...
		{:then data}
			{data}
		{:catch error}
			Failed: {error.message}
		{/await}
	{:else}
		&nbsp;
	{/if}
</div>

<div class="w3-col w3-third w3-center">
	<button class="w3-btn w3-ripple w3-theme w3-round" onclick={() => (die = roll(faces))}>
		Roll
	</button>
</div>

<style>
</style>
