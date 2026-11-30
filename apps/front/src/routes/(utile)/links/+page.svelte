<script>
	import { API_URL } from '#lib/Env.js';
	import Header from '#lib/components/Header.svelte';
	import { onMount } from 'svelte';

	/**
	 * @type {any[]}
	 */
	let links = $state([]);
	let next = $state('');
	let initialLoadDone = $state(false);

	let searchTerm = $state('');
	let loadingMore = $state(false);
	let searching = $state(false);
	/**
	 * @type {HTMLInputElement | undefined}
	 */
	let inputField = $state();

	onMount(async () => {
		inputField?.focus();

		const res = await fetch(API_URL + '/links', {
			method: 'GET',
			headers: {
				Accept: 'application/json'
			}
		});

		const data = await res.json();

		links = data.links;
		next = data.next;
		initialLoadDone = true;
	});

	const loadMore = async () => {
		if (initialLoadDone == false) return;

		loadingMore = true;
		const res = await fetch(API_URL + '/links?start=' + next, {
			method: 'GET',
			headers: {
				Accept: 'application/json'
			}
		});

		const data = await res.json();

		links = links.concat(data.links);
		next = data.next;
	};

	/**
	 * @param {string} term
	 */
	async function search(term) {
		if (initialLoadDone == false) return;

		searching = true;
		links = [];
		const res = await fetch(API_URL + '/links?search=' + encodeURIComponent(term), {
			method: 'GET',
			headers: {
				Accept: 'application/json'
			}
		});

		const data = await res.json();

		links = data.links;
		next = data.next;
		searching = false;
	}

	const onKeyDown = (/** @type {{ keyCode: number; }} */ e) => {
		// ESCAPE
		if (e.keyCode === 27) {
			searchTerm = '';
		}
	};

	const onSubmit = () => {
		search(searchTerm);
	};

	// Tag colors come from Notion; each maps to a readable badge in both themes
	/** @type {Record<string, string>} */
	const tagClasses = {
		blue: 'bg-blue-500/15 text-blue-800 dark:text-blue-300',
		brown: 'bg-amber-800/15 text-amber-900 dark:text-amber-300',
		gray: 'bg-stone-500/15 text-stone-700 dark:text-stone-300',
		green: 'bg-green-500/15 text-green-800 dark:text-green-300',
		orange: 'bg-orange-500/15 text-orange-800 dark:text-orange-300',
		pink: 'bg-pink-500/15 text-pink-800 dark:text-pink-300',
		purple: 'bg-purple-500/15 text-purple-800 dark:text-purple-300',
		red: 'bg-red-500/15 text-red-800 dark:text-red-300',
		yellow: 'bg-yellow-500/20 text-yellow-900 dark:text-yellow-200',
		default: 'bg-base-300 text-base-content'
	};
</script>

<svelte:window onkeydown={onKeyDown} />

<Header
	title="Links"
	subtitle="Curated links for software engineers, on DevOps, game development and more."
/>

<form
	class="flex max-w-2xl gap-2"
	role="search"
	onsubmit={(event) => {
		event.preventDefault();
		onSubmit();
	}}
>
	<label class="flex-1">
		<span class="sr-only">Search the links</span>
		<input
			type="search"
			bind:value={searchTerm}
			bind:this={inputField}
			placeholder="Search…"
			class="input w-full"
		/>
	</label>
	<button type="submit" class="btn btn-primary">Search</button>
</form>

<ul class="mt-6 divide-y divide-base-300 rounded-box border border-base-300">
	{#if searching}
		<li class="p-4"><em>Searching…</em></li>
	{:else if links.length > 0}
		{#each links as link}
			<li class="links-row grid gap-1 p-4 md:grid-cols-[minmax(0,16rem)_1fr_auto] md:gap-4">
				<a
					href={link.url}
					title={link.description}
					target="_blank"
					rel="noopener"
					class="link link-hover truncate font-mono text-sm font-semibold text-primary"
				>
					{link.url.replace(/https?:\/\//, '')}
				</a>
				<p class="line-clamp-2 text-sm text-base-content/80">{link.description}</p>
				<div class="flex flex-wrap gap-1 md:justify-end">
					{#each link.tags as tag}
						<span
							class="rounded-selector px-2 py-0.5 text-xs font-medium {tagClasses[tag.color] ??
								tagClasses.default}"
						>
							{tag.name}
						</span>
					{/each}
				</div>
			</li>
		{/each}
	{:else}
		<li class="p-4"><em>{!initialLoadDone ? 'Loading…' : 'No results.'}</em></li>
	{/if}
</ul>

{#if next != ''}
	<div class="mt-4 text-center">
		{#if loadingMore}
			…
		{:else}
			<button onclick={loadMore} class="btn btn-outline">Load more</button>
		{/if}
	</div>
{/if}
