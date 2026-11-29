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

<Header title="Color Picker" subtitle="Pick a color and accessibility evalutation" />

<ColorPicker
	components={a11yComponents}
	bind:hex
	isAlpha
	a11yColors={[
		{ textHex: '#FFF', reverse: true, placeholder: 'background' },
		{ textHex: '#FFF', bgHex: '#FF0000', reverse: true, placeholder: 'background' },
		{ bgHex: '#FFF', placeholder: 'title', size: 'large' },
		{ bgHex: '#7F7F7F', placeholder: 'button' }
	]}
	isDialog={false}
/>

<p>
	<button class="w3-button w3-round grey" use:copy={{ text: hex, onCopy: () => copied() }}>
		Copy Hex
	</button>
</p>

<style>
	button.grey {
		background-color: #dcdcdc;
	}

	button.grey:hover {
		background-color: #e2e2e2;
	}
</style>
