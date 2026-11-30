<script>
	import Header from '#lib/components/Header.svelte';
	import { notifier } from '#lib/notifications/index.js';
	import { copy } from 'svelte-copy';

	let input = $state('');
	let output = $state('');

	// function to decode base64 strings
	function b64DecodeUnicode() {
		output = decodeURIComponent(
			atob(input)
				.split('')
				.map(function (c) {
					return '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2);
				})
				.join('')
		);
	}

	// function to encode base64 strings
	function b64EncodeUnicode() {
		output = btoa(
			encodeURIComponent(input).replace(/%([0-9A-F]{2})/g, function (match, p1) {
				// TODO: Fix that error
				// @ts-ignore
				return String.fromCharCode('0x' + p1);
			})
		);
	}

	const copied = () => {
		notifier.success('Value copied to clipboard!');
	};
</script>

<Header title="Base64" subtitle="Encode or decode text in Base64." />

<label class="block max-w-3xl">
	<span class="mb-1 block text-sm text-base-content/75">Text</span>
	<textarea bind:value={input} class="textarea w-full font-mono" rows="5"></textarea>
</label>

<div class="mt-3 flex flex-wrap gap-2">
	<button class="btn btn-primary" onclick={b64EncodeUnicode}>Encode</button>
	<button class="btn btn-primary" onclick={b64DecodeUnicode}>Decode</button>
</div>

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
