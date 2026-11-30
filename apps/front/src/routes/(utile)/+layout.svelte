<script>
	import '../../app.css';

	import { page } from '$app/state';
	import { afterNavigate } from '$app/navigation';
	import { PUBLIC_VERSION } from '$app/env/public';
	import Fa from 'svelte-fa';
	import { faArrowUpRightFromSquare, faBars } from '@fortawesome/free-solid-svg-icons';
	import { NotificationDisplay } from '#lib/notifications/index.js';
	import { tools, toolAt } from '#lib/tools.js';

	/** @type {{ children?: import('svelte').Snippet }} */
	let { children } = $props();

	let menuOpen = $state(false);
	afterNavigate(() => (menuOpen = false));

	/** @param {KeyboardEvent} event */
	function closeOnEscape(event) {
		if (event.key === 'Escape') menuOpen = false;
	}

	const tool = $derived(toolAt(page.url.pathname));
	const title = $derived(
		tool ? `${tool.name} — utile.space` : 'utile.space — the Swiss Army Knife webtool'
	);
	const description = $derived(
		tool?.description ??
			'Small web tools for software engineers: DNS, Base64, UUIDs, passwords, timestamps and more.'
	);

	const themes = {
		danger: '#b0615b',
		success: '#5bb065',
		warning: '#b08a5b',
		info: '#5b87b0',
		default: '#dddddd'
	};
</script>

<svelte:window onkeydown={closeOnEscape} />

<svelte:head>
	<title>{title}</title>
	<meta name="description" content={description} />
</svelte:head>

<div class="drawer lg:drawer-open">
	<!-- daisyUI drives the drawer with this checkbox; the buttons below are what people use -->
	<input
		id="menu"
		type="checkbox"
		class="drawer-toggle"
		bind:checked={menuOpen}
		aria-hidden="true"
		tabindex="-1"
	/>

	<div class="drawer-content flex min-h-dvh flex-col">
		<header
			class="sticky top-0 z-10 flex items-center gap-3 border-b border-base-300 bg-base-100/90 px-4 py-2 backdrop-blur lg:hidden"
		>
			<a href="/" aria-label="utile.space, home">
				<img src="/logo.svg" alt="" class="h-9 w-auto" />
			</a>
			<span class="truncate font-mono text-sm text-base-content/75">
				~{tool ? tool.label : '/'}
			</span>
			<button
				type="button"
				class="btn btn-square btn-ghost ml-auto"
				aria-label="Open the menu"
				aria-expanded={menuOpen}
				aria-controls="side-menu"
				onclick={() => (menuOpen = true)}
			>
				<Fa icon={faBars} />
			</button>
		</header>

		<main class="w-full max-w-5xl flex-1 px-4 py-6 sm:px-8 lg:px-12 lg:py-10">
			{@render children?.()}
		</main>

		<footer
			class="border-t border-base-300 px-4 py-4 text-center font-mono text-xs text-base-content/75"
		>
			utile.space v{PUBLIC_VERSION} · © {new Date().getFullYear()} ·
			<a class="link" href="https://sonny.alvesdi.as">sonny.alvesdi.as</a>
		</footer>
	</div>

	<div class="drawer-side z-20">
		<!-- Mouse and touch only: Escape and every link also close the menu -->
		<label for="menu" class="drawer-overlay" aria-hidden="true"></label>
		<aside
			id="side-menu"
			class="flex min-h-full w-64 flex-col border-r border-base-300 bg-base-200 px-5 py-6"
		>
			<a href="/" class="mx-auto block" aria-label="utile.space, home">
				<img src="/logo.svg" alt="" class="w-40" />
			</a>

			<nav class="mt-6 font-mono text-sm" aria-label="Tools">
				<a href="/" class={['tree-link', page.url.pathname === '/' && 'active']}>~/utile.space</a>
				<ul>
					{#each tools as item, i (item.path)}
						<li class="flex">
							<span class="select-none opacity-40" aria-hidden="true">
								{i === tools.length - 1 ? '└─' : '├─'}
							</span>
							{#if item.external}
								<a class="tree-link" href={item.path} target="_blank" rel="external noopener">
									{item.label}<Fa
										icon={faArrowUpRightFromSquare}
										class="ml-1 inline text-[0.6rem]"
									/>
									<span class="sr-only">(opens in a new tab)</span>
								</a>
							{:else}
								<a
									class={['tree-link', tool?.path === item.path && 'active']}
									href={item.path}
									aria-current={tool?.path === item.path ? 'page' : undefined}
								>
									{item.label}
								</a>
							{/if}
						</li>
					{/each}
				</ul>
			</nav>
		</aside>
	</div>
</div>

<NotificationDisplay {themes} />

<style>
	.tree-link {
		padding: 0.1rem 0.35rem;
		border-radius: var(--radius-selector);
		text-decoration: none;
	}
	.tree-link:hover {
		color: var(--color-primary);
		text-decoration: underline;
	}
	.tree-link.active {
		background: var(--color-primary);
		color: var(--color-primary-content);
	}
</style>
