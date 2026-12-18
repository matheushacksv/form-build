// After `vite build`: tell the browser up front which files a page needs, so it asks for
// all of them at once instead of discovering them one round trip at a time (~150 ms each).
//  - the Poppins weights used on first paint;
//  - the JS every page needs;
//  - the JS and CSS of the page being opened, picked by the address (PAGES below).
// File names are hashed, so they are looked up in the build output.
import { readFileSync, readdirSync, writeFileSync } from 'node:fs';

const HTML = 'build/index.html';
const ASSETS = 'build/_app/immutable/assets';
const MANIFEST = '.svelte-kit/output/client/.vite/manifest.json';
const NODES = '.svelte-kit/generated/build/client-optimized/nodes';
const WEIGHTS = ['400', '600', '700'];

/** Address (regular expression) and the route files behind it. */
const PAGES = [
	['^/f/', ['f/[id]/+page.svelte']],
	['^/login', ['login/+page.svelte']],
	['^/forms/', ['(app)/+layout.svelte', '(app)/forms/[id]/+page.svelte']],
	['^/$', ['(app)/+layout.svelte', '(app)/+page.svelte']]
];

function fail(message) {
	console.error(`preload: ${message}`);
	process.exit(1);
}

const fonts = readdirSync(ASSETS).filter((f) =>
	WEIGHTS.some((w) => f.startsWith(`poppins-latin-${w}-normal.`) && f.endsWith('.woff2'))
);
if (fonts.length !== WEIGHTS.length)
	fail(`expected ${WEIGHTS.length} Poppins files, found ${fonts.length}`);

const manifest = JSON.parse(readFileSync(MANIFEST, 'utf8'));
const keys = Object.keys(manifest);

/** The files of manifest entries and everything they import. */
function filesOf(entries) {
	const seen = new Set();
	const files = new Set();
	const visit = (key) => {
		if (seen.has(key)) return;
		seen.add(key);
		const chunk = manifest[key] ?? fail(`${key} is not in the manifest`);
		files.add(`/${chunk.file}`);
		for (const css of chunk.css ?? []) files.add(`/${css}`);
		for (const dep of chunk.imports ?? []) visit(dep);
	};
	entries.forEach(visit);
	return [...files];
}

const keyEnding = (end) => keys.find((k) => k.endsWith(end)) ?? fail(`no ${end} in the manifest`);
/** SvelteKit numbers the routes; each numbered file re-exports its route component. */
const nodes = readdirSync(NODES).map((f) => [f, readFileSync(`${NODES}/${f}`, 'utf8')]);
function nodeOf(route) {
	const node = nodes.find(([, code]) => code.includes(`src/routes/${route}`));
	return node ? keyEnding(`/nodes/${node[0]}`) : fail(`route ${route} not found`);
}

const page = readFileSync(HTML, 'utf8');
if (!page.includes('</head>')) fail(`no </head> in ${HTML}`);

// Entry points, root layout and error page: SvelteKit loads them on every address.
const common = filesOf([
	keyEnding('/client/entry.js'),
	keyEnding('/client/client-entry.js'),
	keyEnding('/client-optimized/app.js'),
	keyEnding('/nodes/0.js'),
	keyEnding('/nodes/1.js')
]);
const isJs = (f) => f.endsWith('.js');
const perPage = PAGES.map(([address, routes]) => [
	address,
	filesOf(routes.map(nodeOf)).filter((f) => !common.includes(f))
]);

const tags = [
	...common.filter(isJs).map((f) => `<link rel="modulepreload" href="${f}">`),
	`<script>${JSON.stringify(perPage)}.some(function (p) {
	if (!new RegExp(p[0]).test(location.pathname)) return false;
	p[1].forEach(function (f) {
		var l = document.createElement('link');
		var js = /\\.js$/.test(f);
		l.rel = js ? 'modulepreload' : 'preload';
		if (!js) l.as = 'style';
		l.crossOrigin = ''; // how Vite asks for them; otherwise they download twice
		l.href = f;
		document.head.appendChild(l);
	});
	return true;
});</script>`,
	...fonts.map(
		(f) =>
			`<link rel="preload" href="/_app/immutable/assets/${f}" as="font" type="font/woff2" crossorigin>`
	)
];
// A function, so "$" in the text is not read as a replacement pattern.
writeFileSync(
	HTML,
	page.replace('</head>', () => `${tags.join('')}</head>`)
);
console.log(
	`preload: ${fonts.length} fonts, ${common.length} common files, ` +
		perPage.map(([address, files]) => `${files.length} for ${address}`).join(', ')
);
