<script>
	import Header from '#lib/components/Header.svelte';
	import JSONTree from '@sveltejs/svelte-json-tree';

	let input = $state('');
	/**
	 * @type {any}
	 */
	let json = $state(undefined);

	/**
	 * @param {string} jsonString
	 */
	function getTreeView(jsonString) {
		if (jsonString) {
			console.log('Received ', jsonString);
			try {
				json = JSON.parse(jsonString);
			} catch {
				json = undefined;
			}
		}
	}

	$effect(() => {
		getTreeView(input);
	});
</script>

<Header title="JSON Tree View" subtitle="Paste a JSON document to explore it as a tree." />

<div class="grid gap-4 md:grid-cols-2">
	<label>
		<span class="mb-1 block text-sm text-base-content/75">JSON</span>
		<textarea bind:value={input} class="textarea h-80 w-full font-mono text-sm"></textarea>
	</label>

	<div class="json-tree min-h-80 overflow-auto rounded-box border border-base-300 bg-base-200 p-4">
		{#if json}
			<JSONTree value={json} defaultExpandedLevel={1} />
		{:else}
			<p class="text-sm text-base-content/75">The tree appears here.</p>
		{/if}
	</div>
</div>

<style>
	/* Theme colors, so the tree stays readable in light and dark */
	.json-tree {
		--json-tree-font-family: var(--font-mono);
		--json-tree-font-size: 0.875rem;
		--json-tree-li-line-height: 1.5;
		--json-tree-property-color: var(--color-base-content);
		--json-tree-string-color: var(--color-primary);
		--json-tree-symbol-color: var(--color-primary);
		--json-tree-regex-color: var(--color-primary);
		--json-tree-number-color: var(--color-secondary);
		--json-tree-boolean-color: var(--color-secondary);
		--json-tree-function-color: var(--color-secondary);
		--json-tree-label-color: var(--color-accent);
		--json-tree-arrow-color: color-mix(in oklab, var(--color-base-content) 55%, transparent);
		--json-tree-operator-color: color-mix(in oklab, var(--color-base-content) 55%, transparent);
		--json-tree-null-color: color-mix(in oklab, var(--color-base-content) 60%, transparent);
		--json-tree-undefined-color: color-mix(in oklab, var(--color-base-content) 60%, transparent);
		--json-tree-date-color: color-mix(in oklab, var(--color-base-content) 60%, transparent);
	}
</style>
