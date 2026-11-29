import { defineEnvVars } from '@sveltejs/kit/env';

// SvelteKit 3 only exposes environment variables declared here.
export const variables = defineEnvVars({
	// Shown in the footer (src/app.html). Set at run time by the deployment (.env from CI).
	PUBLIC_VERSION: {
		public: true,
		schema: (value) => value ?? ''
	}
});
