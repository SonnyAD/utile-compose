<script>
	import { notifier } from '#lib/notifications/index.js';
	import { API_URL } from '#lib/Env.js';
	import Header from '#lib/components/Header.svelte';

	import { copy } from 'svelte-copy';
	import Fa from 'svelte-fa';
	import { faSync } from '@fortawesome/free-solid-svg-icons';
	import { onMount } from 'svelte';

	/**
	 * @param {string} ip
	 */
	function openIPDetails(ip) {
		let win = window.open('https://ip.alvesdi.as/?ip=' + encodeURIComponent(ip), '_blank');
		win?.focus();
	}

	/**
	 * @type {string}
	 */
	let domain = $state('');
	/**
	 * @type {string}
	 */
	let type = $state('');
	/**
	 * @type {any | undefined}
	 */
	let currentDomain = $state();
	/**
	 * @type {any | undefined}
	 */
	let currentType = $state();
	/**
	 * @type {Promise<any> | undefined}
	 */
	let resolution = $state();
	/**
	 * @type {HTMLInputElement | null}
	 */
	let inputField = $state(null);

	onMount(() => {
		inputField?.focus();
	});

	const roll = async (/** @type {string} */ type, /** @type {string} */ domain) => {
		const path = (type ? `/dns/${type}/` : '/dns/') + encodeURIComponent(domain);
		const res = await fetch(API_URL + path, {
			method: 'GET',
			headers: {
				Accept: 'application/json'
			}
		});

		if (inputField != null) inputField.value = '';
		currentDomain = domain;
		currentType = type;
		return await res.json();
	};

	function resolve() {
		currentDomain = domain;
		domain = '';
		resolution = roll(type, currentDomain);
	}

	const copied = () => {
		notifier.success('Copied to clipboard!');
	};

	/**
	 * One row per record: what to show, what to copy, and the IP to look up for A records.
	 * @param {any} data
	 * @returns {{ text: string, copy: string, ip?: string }[]}
	 */
	function rowsOf(data) {
		const r = data?.resolution ?? {};
		switch (data?.type) {
			case 'dns':
				return (r.addresses ?? []).map((/** @type {string} */ a) => ({ text: a, copy: a, ip: a }));
			case 'aaaa':
			case 'ns':
				return (r.hosts ?? []).map((/** @type {string} */ h) => ({ text: h, copy: h }));
			case 'mx':
				return (r.records ?? []).map((/** @type {any} */ m) => ({
					text: `${m.host} ${m.pref}`,
					copy: m.host
				}));
			case 'caa':
				return (r.records ?? []).map((/** @type {any} */ c) => ({
					text: `${c.flag} ${c.tag} ${c.value}`,
					copy: c.value
				}));
			case 'txt':
				return (r.values ?? []).map((/** @type {string} */ v) => ({ text: v, copy: v }));
			case 'ptr':
				return (r.domains ?? []).map((/** @type {string} */ d) => ({ text: d, copy: d }));
			case 'cname':
			case 'dmarc':
				return r.value ? [{ text: r.value, copy: r.value }] : [];
			default:
				return [];
		}
	}
</script>

<Header
	title="DNS Resolver"
	subtitle="Resolve DNS records: A, AAAA, CAA, CNAME, DMARC, MX, NS, TXT, or PTR for an IP."
/>

<form
	onsubmit={(event) => {
		event.preventDefault();
		resolve();
	}}
	class="flex max-w-2xl flex-wrap items-end gap-2"
>
	<label class="w-full sm:flex-1">
		<span class="mb-1 block text-sm text-base-content/75">{type === 'ptr' ? 'IP' : 'Domain'}</span>
		<input
			bind:value={domain}
			bind:this={inputField}
			type="text"
			name="domain"
			placeholder={type === 'ptr' ? '1.1.1.1' : 'example.com'}
			autocapitalize="off"
			spellcheck="false"
			class="input w-full font-mono"
		/>
	</label>
	<label>
		<span class="mb-1 block text-sm text-base-content/75">Record</span>
		<select name="type" bind:value={type} class="select w-32">
			<option value="">A</option>
			<option value="aaaa">AAAA</option>
			<option value="caa">CAA</option>
			<option value="cname">CNAME</option>
			<option value="dmarc">DMARC</option>
			<option value="mx">MX</option>
			<option value="ns">NS</option>
			<option value="txt">TXT</option>
			<option value="ptr">PTR</option>
		</select>
	</label>
	<button disabled={!domain} type="submit" class="btn btn-primary">Resolve</button>
</form>

{#if resolution}
	<div class="mt-6 max-w-3xl overflow-x-auto rounded-box border border-base-300">
		<table class="table">
			<thead>
				<tr>
					<th class="font-mono text-base-content">{currentDomain}</th>
					<th class="text-right">
						<button
							class="btn btn-ghost btn-sm"
							aria-label="Resolve again"
							onclick={() => (resolution = roll(currentType, currentDomain))}
						>
							<Fa icon={faSync} />
						</button>
					</th>
				</tr>
			</thead>
			<tbody>
				{#await resolution}
					<tr><td colspan="2">…</td></tr>
				{:then data}
					{#each rowsOf(data) as row}
						<tr>
							<td class="font-mono break-all">{row.text}</td>
							<td class="text-right whitespace-nowrap">
								{#if row.ip}
									<button class="btn btn-ghost btn-sm" onclick={() => openIPDetails(row.ip ?? '')}>
										Details
									</button>
								{/if}
								<button
									class="btn btn-outline btn-sm"
									use:copy={{ text: row.copy, onCopy: () => copied() }}
								>
									Copy
								</button>
							</td>
						</tr>
					{:else}
						<tr><td colspan="2"><em>No record found</em></td></tr>
					{/each}
				{:catch error}
					<tr><td colspan="2"><em>No record found ({error.message})</em></td></tr>
				{/await}
			</tbody>
		</table>
	</div>
{/if}
