// After `vite build`: preload the Poppins weights used on first paint, so the text
// does not wait for the JS to render before the font download even starts.
// The file names are hashed, so they are looked up in the build output.
import { readFileSync, readdirSync, writeFileSync } from 'node:fs';

const dir = 'build/_app/immutable/assets';
const html = 'build/index.html';
const weights = ['400', '600', '700'];

const files = readdirSync(dir).filter((f) =>
	weights.some((w) => f.startsWith(`poppins-latin-${w}-normal.`) && f.endsWith('.woff2'))
);
if (files.length !== weights.length) {
	console.error(`preload-fonts: expected ${weights.length} Poppins files, found ${files.length}`);
	process.exit(1);
}

const links = files
	.map(
		(f) =>
			`<link rel="preload" href="/_app/immutable/assets/${f}" as="font" type="font/woff2" crossorigin>`
	)
	.join('');
const page = readFileSync(html, 'utf8');
if (!page.includes('</head>')) {
	console.error('preload-fonts: no </head> in build/index.html');
	process.exit(1);
}
writeFileSync(html, page.replace('</head>', `${links}</head>`));
console.log(`preload-fonts: ${files.join(', ')}`);
