<script>
	/**
	 * @typedef {Object} Props
	 * @property {string} title
	 * @property {string} [subtitle]
	 * @property {string} [logo]
	 * @property {number} [clientWidth]
	 */

	/** @type {Props} */
	let { title, subtitle = '', logo = undefined, clientWidth = $bindable(0) } = $props();
</script>

<header class="mb-6">
	<h1 class="flex items-center gap-3 font-mono text-2xl font-semibold sm:text-3xl">
		<span class="text-primary select-none" aria-hidden="true">$</span>
		{#if logo}<img src={logo} alt="" width="48" />{/if}
		<span>{title}</span>
	</h1>
	{#if subtitle}
		<p class="mt-2 text-base-content/75" bind:clientWidth>{subtitle}</p>
	{/if}
</header>
