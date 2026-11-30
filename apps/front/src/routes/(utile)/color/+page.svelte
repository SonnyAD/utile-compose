<script>
	import Header from '#lib/components/Header.svelte';
	import { notifier } from '#lib/notifications/index.js';
	import { copy } from 'svelte-copy';

	import ColorPicker, { A11yVariant } from 'svelte-awesome-color-picker';

	// The library's own A11yVariant does not match its Components type (v4.1.3), so we widen it.
	const a11yComponents = /** @type {any} */ (A11yVariant);

	// default theme color
	let hex = $state('#c83737');

	const copied = () => {
		notifier.success('String copied to clipboard!');
	};
</script>

<Header title="Color Picker" subtitle="Pick a color and check its contrast with text." />

<div class="color-picker max-w-md">
	<ColorPicker
		components={a11yComponents}
		bind:hex
		isAlpha
		a11yColors={[
			{ textHex: '#FFF', reverse: true, placeholder: 'white text' },
			{ textHex: '#000', reverse: true, placeholder: 'black text' },
			{ bgHex: '#FFF', placeholder: 'title', size: 'large' },
			{ bgHex: '#7F7F7F', placeholder: 'button' }
		]}
		isDialog={false}
	/>
</div>

<button class="btn btn-outline mt-4" use:copy={{ text: hex ?? '', onCopy: () => copied() }}>
	Copy Hex
</button>

<style>
	/* The picker brings its own light styles; keep it readable on the dark theme too */
	.color-picker {
		color: #1f1d1b;
	}
</style>
