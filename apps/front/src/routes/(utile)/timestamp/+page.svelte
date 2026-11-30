<script>
	import Header from '#lib/components/Header.svelte';
	import { notifier } from '#lib/notifications/index.js';
	import { copy } from 'svelte-copy';

	let input = $state('');
	let output = $state('');

	// function to convert timestamp to date
	function convertTimestamp() {
		let timestamp = input;
		let d = new Date(parseInt(timestamp) * 1000), // Convert the passed timestamp to milliseconds
			yyyy = d.getFullYear(),
			mm = ('0' + (d.getMonth() + 1)).slice(-2), // Months are zero based. Add leading 0.
			dd = ('0' + d.getDate()).slice(-2), // Add leading 0.
			hh = d.getHours(),
			h = hh,
			min = ('0' + d.getMinutes()).slice(-2), // Add leading 0.
			ampm = 'AM',
			time;

		if (hh > 12) {
			h = hh - 12;
			ampm = 'PM';
		} else if (hh === 12) {
			h = 12;
			ampm = 'PM';
		} else if (hh == 0) {
			h = 12;
		}

		// ie: 2013-02-18, 8:35 AM
		time = yyyy + '-' + mm + '-' + dd + ', ' + h + ':' + min + ' ' + ampm;

		output = time;
	}

	// function to convert date to timestamp
	function convertDateToTimestamp() {
		let date = input;
		let d = new Date(date),
			timestamp = d.getTime() / 1000;

		output = timestamp.toString();
	}

	const copied = () => {
		notifier.success('Copied to clipboard!');
	};
</script>

<Header title="Timestamp" subtitle="Convert a Unix timestamp to a date, and back." />

<label class="block max-w-3xl">
	<span class="mb-1 block text-sm text-base-content/75">Timestamp or date</span>
	<textarea bind:value={input} class="textarea w-full font-mono" rows="3"></textarea>
</label>

<div class="mt-3 flex flex-wrap gap-2">
	<button class="btn btn-primary" onclick={convertTimestamp}>To Date</button>
	<button class="btn btn-primary" onclick={convertDateToTimestamp}>To Timestamp</button>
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
