<script>
	import Header from '#lib/components/Header.svelte';
	import Die from '#lib/Die.svelte';

	let customDie = $state(50);
</script>

<Header
	title="Dice"
	subtitle="Roll one of the most common dice, or any die from 2 to 100 faces. The result is also copied to your clipboard."
/>

<div class="max-w-xl overflow-x-auto rounded-box border border-base-300">
	<table class="table">
		<thead class="text-base-content/80">
			<tr>
				<th>Die</th>
				<th>Result</th>
				<th><span class="sr-only">Action</span></th>
			</tr>
		</thead>
		<tbody>
			{#each ['2', '6', '20', '100'] as faces (faces)}
				<tr>
					<th class="w-32"><img src="/d{faces}.svg" alt="D{faces}" class="h-10 w-auto" /></th>
					<Die {faces} />
				</tr>
			{/each}
			<tr>
				<th>
					<label for="customDie" class="block font-normal">Custom: d{customDie}</label>
					<input
						type="range"
						step="1"
						min="2"
						max="100"
						bind:value={customDie}
						id="customDie"
						class="range range-primary range-xs mt-2 w-28"
					/>
				</th>
				<Die faces={String(customDie)} />
			</tr>
		</tbody>
	</table>
</div>

<p class="mt-3 text-sm text-base-content/75">Click a button again to roll again.</p>
