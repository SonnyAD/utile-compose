<script>
	import Header from '#lib/components/Header.svelte';
	import { notifier } from '#lib/notifications/index.js';
	import { copy } from 'svelte-copy';
	import { API_URL } from '#lib/Env.js';
	import { onMount } from 'svelte';

	/**
	 * @type {Promise<string> | undefined}
	 */
	let output = $state();

	let websocketOutput = '';

	/**
	 * @type {WebSocket}
	 */
	let conn;

	let previousConstant = $state('');
	let page = 0;

	onMount(() => {
		const WS_URL = API_URL.replace('https://', 'wss://');
		conn = new WebSocket(WS_URL + '/math/ws');

		conn.onclose = function (evt) {
			console.log('Websocket connection lost: ' + evt.reason);
		};

		conn.onmessage = function (evt) {
			websocketOutput += evt.data;
			output = new Promise((resolve) => {
				resolve(websocketOutput);
			});
		};
	});

	/**
	 * @param {string} constantName
	 */
	async function compute(constantName) {
		resetOutput();

		const res = await fetch(API_URL + '/math/' + constantName, {
			method: 'GET'
		});

		return await res.text();
	}

	function resetOutput() {
		output = new Promise((resolve) => resolve(''));
		websocketOutput = '';
		previousConstant = '';
	}

	/**
	 * @param {string} constantName
	 */
	function requestPage(constantName) {
		// Make sure websocket is on
		if (!conn) {
			return false;
		}

		// To swap between pi and tau
		if (previousConstant == '' || previousConstant != constantName) {
			resetOutput();
			previousConstant = constantName;
			page = 0;
		} else {
			page++;
		}

		// send page request, page size 1000
		conn.send(constantName + ' ' + page.toString() + ', 1000');
	}

	function nextPage() {
		requestPage(previousConstant);
	}

	// Lazy-loading logic
	let y = $state(0);
	let innerHeight = $state(0);
	let clientHeight = $state(0);

	$effect(() => {
		if (previousConstant != '') {
			const scrolledTo = y + innerHeight;
			const threshold = 30;
			const hasReachedBottom = clientHeight - threshold <= scrolledTo;
			if (hasReachedBottom) nextPage();
		}
	});

	const copied = () => {
		notifier.success('Value copied to clipboard!');
	};
</script>

<svelte:window bind:scrollY={y} bind:innerHeight />

<Header
	title="Some mathematics stuff"
	subtitle="π and τ, computed on the fly or read up to a million decimals."
/>

<div class="grid max-w-2xl gap-2 sm:grid-cols-2">
	<button class="btn btn-primary" onclick={() => (output = compute('pi'))}>
		Compute &pi; 10K first decimals
	</button>
	<button class="btn btn-primary" onclick={() => (output = compute('tau'))}>
		Compute &tau; 10K first decimals
	</button>
	<button class="btn btn-outline" onclick={() => requestPage('pi')}>
		Lazy load &pi; 1M first decimals
	</button>
	<button class="btn btn-outline" onclick={() => requestPage('tau')}>
		Lazy load &tau; 1M first decimals
	</button>
</div>

<div bind:clientHeight class="mt-6">
	<div title="result" class="break-all">
		{#if output}
			{#await output}
				…
			{:then data}
				{#if data}
					<button class="btn btn-outline btn-sm" use:copy={{ text: data, onCopy: () => copied() }}>
						Copy
					</button>
					<p class="mt-3 rounded-box border border-base-300 bg-base-200 p-4 font-mono text-sm">
						{data}
					</p>
				{/if}
			{:catch error}
				Failed: {error.message}
			{/await}
		{/if}
	</div>
</div>
