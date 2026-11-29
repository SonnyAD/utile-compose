import { defineEnvVars } from '@sveltejs/kit/env';
import pkg from '../package.json' with { type: 'json' };

// SvelteKit 3 only exposes environment variables declared here.
export const variables = defineEnvVars({
	// Shown in the footer (src/app.html). Defaults to the version in package.json.
	PUBLIC_VERSION: {
		public: true,
		schema: (value) => value || pkg.version
	}
});
