<script>
	import { onMount } from 'svelte';
	import Header from '#lib/components/Header.svelte';
	import { notifier } from '#lib/notifications/index.js';
	import { copy } from 'svelte-copy';

	let password = $state('');

	// The 94 printable ASCII characters, from '!' (33) to '~' (126)
	const CHARSET_SIZE = 94;
	const LENGTH = 20;

	// Generate a random password of 20 printable characters with the browser's
	// cryptographic random generator. Bytes of 188 or more are rejected so that
	// every character has the same chance (256 is not a multiple of 94).
	const generatePassword = () => {
		let result = '';
		while (result.length < LENGTH) {
			for (const byte of crypto.getRandomValues(new Uint8Array(LENGTH))) {
				if (byte >= 2 * CHARSET_SIZE) continue;
				result += String.fromCharCode(33 + (byte % CHARSET_SIZE));
				if (result.length === LENGTH) break;
			}
		}
		password = result;
		return password;
	};

	const copied = () => {
		notifier.success('Password copied to clipboard!', 1000);
	};

	onMount(() => {
		generatePassword();
	});
</script>

<Header
	title="Password Generator"
	subtitle="20 random printable characters, generated in your browser only."
/>

<output
	id="result"
	class="block rounded-box border border-base-300 bg-base-200 p-4 font-mono text-lg break-all"
	aria-live="polite"
>
	{password || '\u00a0'}
</output>

<div class="mt-4 flex flex-wrap gap-2">
	<button class="btn btn-primary" onclick={generatePassword}>Generate</button>
	<button class="btn btn-outline" use:copy={{ text: password, onCopy: () => copied() }}>
		Copy
	</button>
</div>
