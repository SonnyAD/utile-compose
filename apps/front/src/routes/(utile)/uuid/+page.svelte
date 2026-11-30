<script>
	import Header from '#lib/components/Header.svelte';
	import { notifier } from '#lib/notifications/index.js';
	import { onMount } from 'svelte';
	import { copy } from 'svelte-copy';
	import { v1 as uuidv1, v4 as uuidv4, v7 as uuidv7 } from 'uuid';

	let output = $state('');

	function generateUUIDv1() {
		output = uuidv1();
	}

	function generateUUIDv4() {
		output = uuidv4();
	}

	function generateUUIDv7() {
		output = uuidv7();
	}

	const copied = () => {
		notifier.success('UUID copied to clipboard!');
	};

	onMount(() => {
		generateUUIDv4();
	});
</script>

<Header title="Generate UUIDs" subtitle="Generate a UUID of the version you want." />

<div class="flex flex-wrap gap-2">
	<button class="btn btn-primary" onclick={generateUUIDv1}>Generate v1</button>
	<button class="btn btn-primary" onclick={generateUUIDv4}>Generate v4</button>
	<button class="btn btn-primary" onclick={generateUUIDv7}>Generate v7</button>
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
