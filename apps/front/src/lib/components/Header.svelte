<script>
	/**
	 * @typedef {Object} Props
	 * @property {any} title
	 * @property {any} subtitle
	 * @property {any} [logo]
	 * @property {number} [clientWidth]
	 */

	/** @type {Props} */
	let { title, subtitle, logo = undefined, clientWidth = $bindable(0) } = $props();
</script>

<h1 class="w3-xxlarge">
	{#if logo}<img src={logo} alt="Logo" width="64px" />{/if}{title}
</h1>

<p bind:clientWidth>{subtitle}</p>

<style>
	h1 {
		font-family: monospace;
	}

	p {
		font-family: system-ui;
		font-weight: lighter;
	}
</style>
