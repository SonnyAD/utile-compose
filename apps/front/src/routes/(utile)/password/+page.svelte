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
	subtitle="Use this page to generate password on client side (only)."
/>

{#if password}
	<p id="result">{password}</p>
{:else}
	<p>&nbsp;</p>
{/if}

<p>
	<button class="w3-button w3-round grey" use:copy={{ text: password, onCopy: () => copied() }}>
		Copy
	</button>

	<button class="w3-button w3-ripple w3-theme w3-round" onclick={generatePassword}>Generate</button>
</p>

<style>
	button.grey {
		background-color: #dcdcdc;
	}

	button.grey:hover {
		background-color: #e2e2e2;
	}
</style>
