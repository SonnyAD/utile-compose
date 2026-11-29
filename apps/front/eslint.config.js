import js from '@eslint/js';
import svelte from 'eslint-plugin-svelte';
import prettier from 'eslint-config-prettier';
import globals from 'globals';

export default [
	{
		ignores: ['build/', '.svelte-kit/', 'node_modules/', 'test-results/', 'playwright-report/']
	},
	js.configs.recommended,
	...svelte.configs.recommended,
	prettier,
	...svelte.configs.prettier,
	{
		languageOptions: {
			globals: {
				...globals.browser,
				...globals.node
			}
		},
		rules: {
			// The site is served from the domain root (no paths.base), so resolve() on links adds nothing.
			'svelte/no-navigation-without-resolve': ['error', { ignoreLinks: true }],
			// Lists here are display-only and replaced wholesale. Keys would come from external data
			// (DNS answers, API links), and a duplicate key throws at runtime in Svelte 5.
			'svelte/require-each-key': 'off'
		}
	}
];
