import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vitest/config';
import { playwright } from '@vitest/browser-playwright';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { loadEnv } from 'vite';

// The Go API reads PORT from the repo-root .env; use the same value for the dev proxy.
const apiPort = loadEnv('development', '..', '').PORT || '8080';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// SPA build (ssr is off): static files plus index.html as the fallback for every route.
			// In production nginx serves build/ and Traefik sends /api/* to the Go API.
			adapter: adapter({ fallback: 'index.html' }),
			// One JS file and one CSS file: the server is far from most users (~150 ms per
			// round trip), so fewer sequential requests beat smaller per-page chunks.
			output: { bundleStrategy: 'single' }
		})
	],
	server: {
		// Dev only: forward /api/* to the Go API so the browser sees a single origin (no CORS).
		proxy: {
			'/api': {
				target: `http://localhost:${apiPort}`,
				rewrite: (path) => path.replace(/^\/api/, '')
			}
		}
	},
	test: {
		expect: { requireAssertions: true },
		projects: [
			{
				extends: './vite.config.ts',
				test: {
					name: 'client',
					browser: {
						enabled: true,
						provider: playwright(),
						instances: [{ browser: 'chromium', headless: true }]
					},
					include: ['src/**/*.svelte.{test,spec}.{js,ts}'],
					exclude: ['src/lib/server/**']
				}
			},

			{
				extends: './vite.config.ts',
				test: {
					name: 'server',
					environment: 'node',
					include: ['src/**/*.{test,spec}.{js,ts}'],
					exclude: ['src/**/*.svelte.{test,spec}.{js,ts}']
				}
			}
		]
	}
});
