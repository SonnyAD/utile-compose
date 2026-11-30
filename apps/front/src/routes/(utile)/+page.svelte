<script>
	import Fa from 'svelte-fa';
	import { faArrowUpRightFromSquare } from '@fortawesome/free-solid-svg-icons';
	import { tools } from '#lib/tools.js';
</script>

<section aria-labelledby="home-title">
	<p class="font-mono text-sm text-base-content/75">
		<span class="text-primary">~/utile.space</span> $ ls
	</p>
	<h1 id="home-title" class="mt-2 font-mono text-2xl font-semibold sm:text-3xl">
		The Swiss Army Knife webtool
	</h1>
	<p class="mt-2 max-w-prose text-base-content/75">
		Small tools I wanted at hand, mostly for software engineers. Everything runs in your browser or
		on the free utile.space API.
	</p>

	<ul class="mt-8 grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
		{#each tools as tool (tool.path)}
			<li>
				<a
					href={tool.path}
					target={tool.external ? '_blank' : undefined}
					rel={tool.external ? 'external noopener' : undefined}
					class="group flex h-full gap-4 rounded-box border border-base-300 bg-base-100 p-4 transition-colors hover:border-primary hover:bg-base-200 focus-visible:outline-2 focus-visible:outline-primary"
				>
					<span
						class="flex size-10 shrink-0 items-center justify-center rounded-field bg-base-200 text-primary group-hover:bg-primary group-hover:text-primary-content"
					>
						<Fa icon={tool.icon} />
					</span>
					<span class="min-w-0">
						<span class="block font-mono font-semibold">
							{tool.label}
							{#if tool.external}
								<Fa icon={faArrowUpRightFromSquare} class="ml-1 inline text-xs opacity-60" />
								<span class="sr-only">(opens in a new tab)</span>
							{/if}
						</span>
						<span class="mt-1 block text-sm text-base-content/75">{tool.description}</span>
					</span>
				</a>
			</li>
		{/each}
	</ul>
</section>
