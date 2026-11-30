<script>
	import Header from '#lib/components/Header.svelte';

	let input = $state('');
	/**
	 * @type {string | undefined}
	 */
	let output = $state();

	// function to convert JSON to CSV and keeping the labels
	/**
	 * @param {string} objArray
	 */
	function jsonToCSVWithLabels(objArray) {
		var array = typeof objArray != 'object' ? JSON.parse(objArray) : objArray;
		var str = '';

		for (var index in array[0]) {
			str += index + ',';
		}
		str = str.slice(0, -1);
		str += '\r\n';

		for (var i = 0; i < array.length; i++) {
			var line = '';
			for (index in array[i]) {
				if (line != '') line += ',';

				line += array[i][index];
			}

			str += line + '\r\n';
		}
		return str;
	}

	$effect(() => {
		try {
			let result = jsonToCSVWithLabels(input);
			output = result;
		} catch {
			// Do nothing
		}
	});
</script>

<Header title="JSON 2 CSV" subtitle="Convert a JSON array into CSV, with a header row." />

<div class="grid gap-4 md:grid-cols-2">
	<label>
		<span class="mb-1 block text-sm text-base-content/75">JSON</span>
		<textarea id="input" bind:value={input} class="textarea h-80 w-full font-mono text-sm"
		></textarea>
	</label>
	<label>
		<span class="mb-1 block text-sm text-base-content/75">CSV</span>
		<textarea
			id="output"
			bind:value={output}
			class="textarea h-80 w-full bg-base-200 font-mono text-sm"
			readonly></textarea>
	</label>
</div>
