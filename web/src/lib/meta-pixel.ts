// Meta Pixel on the public form, same approach as the landing pages (lp-desafio):
// - loads late (first scroll or 4 s) so fbevents.js does not freeze the phone while the
//   page appears; a conversion before that loads it right away;
// - cookies are allowed until refused (LGPD notice); refusing revokes the Pixel;
// - the conversion fires only after the API accepted the response, with the same
//   event_id the server sends to the Conversions API, so Meta counts it once.

type Fbq = ((...args: unknown[]) => void) & {
	callMethod?: (...args: unknown[]) => void;
	queue?: unknown[];
	push?: unknown;
	loaded?: boolean;
	version?: string;
};
type Win = Window & { fbq?: Fbq; _fbq?: Fbq };

export type Consent = 'aceito' | 'recusado';
/** Same key as the landing pages. */
export const CONSENT_KEY = 'ge-consentimento-cookies';

export function readConsent(): Consent | null {
	try {
		const v = localStorage.getItem(CONSENT_KEY);
		return v === 'aceito' || v === 'recusado' ? v : null;
	} catch {
		return null; // storage blocked (private mode, iframe): default applies
	}
}

function saveConsent(c: Consent) {
	try {
		localStorage.setItem(CONSENT_KEY, c);
	} catch {
		// choice lasts for this visit only
	}
}

function cookie(name: string): string {
	const m = document.cookie.match(new RegExp('(?:^|; )' + name + '=([^;]*)'));
	return m ? decodeURIComponent(m[1]) : '';
}

/** _fbc cookie, or one built from an ad click id (fb.1.<ms>.<fbclid>). */
export function fbcValue(cookieValue: string, fbclid: string, now = Date.now()): string {
	if (cookieValue) return cookieValue;
	return fbclid ? `fb.1.${now}.${fbclid}` : '';
}

export interface Tracking {
	event_id: string;
	fbp?: string;
	fbc?: string;
	event_source_url: string;
}

/** Matching data sent with the response (the server adds IP and user agent). */
export function collectTracking(fbclid = ''): Tracking {
	const out: Tracking = { event_id: crypto.randomUUID(), event_source_url: location.href };
	const fbp = cookie('_fbp');
	const fbc = fbcValue(cookie('_fbc'), fbclid);
	if (fbp) out.fbp = fbp;
	if (fbc) out.fbc = fbc;
	return out;
}

let pixelId = '';

function install() {
	const w = window as Win;
	if (w.fbq || !pixelId || readConsent() === 'recusado') return;
	// Official snippet: a queue that fbevents.js drains once it loads.
	const n: Fbq = function (...args: unknown[]) {
		if (n.callMethod) n.callMethod(...args);
		else n.queue!.push(args);
	};
	n.push = n;
	n.loaded = true;
	n.version = '2.0';
	n.queue = [];
	w.fbq = n;
	w._fbq ??= n;
	const s = document.createElement('script');
	s.async = true;
	s.src = 'https://connect.facebook.net/en_US/fbevents.js';
	document.head.appendChild(s);
	n('init', pixelId);
	n('track', 'PageView');
}

/** Runs fn once: on the first scroll or after ms, whichever comes first. */
function afterInteraction(fn: () => void, ms = 4000) {
	const events = ['scroll', 'wheel'] as const;
	let done = false;
	const run = () => {
		if (done) return;
		done = true;
		clearTimeout(timer);
		for (const e of events) window.removeEventListener(e, run);
		fn();
	};
	const timer = setTimeout(run, ms);
	for (const e of events) window.addEventListener(e, run, { passive: true });
}

/** Starts the Pixel for this form (no-op without an id or after a refusal). */
export function startPixel(id: string) {
	if (!id || typeof window === 'undefined') return;
	pixelId = id;
	if (readConsent() === 'recusado') return;
	afterInteraction(() => {
		install();
		showConsentNotice();
	});
}

/** Fires the conversion in the browser with the server's event_id (deduplicated). */
export function trackConversion(eventName: string, eventId: string, data: Record<string, unknown>) {
	if (!pixelId || readConsent() === 'recusado') return;
	install(); // sent before the late load: load now, the queue keeps the event
	(window as Win).fbq?.('track', eventName, data, { eventID: eventId });
}

const NOTICE_CSS = `
.fb-cookies{position:fixed;left:12px;right:12px;bottom:calc(12px + env(safe-area-inset-bottom));z-index:2147483000;max-width:560px;margin:0 auto;display:flex;flex-wrap:wrap;align-items:center;gap:10px 14px;padding:12px 14px;border-radius:14px;background:#111311;border:1px solid #2C3A2F;box-shadow:0 12px 32px rgba(0,0,0,.35);color:#F5F5F3;font-family:inherit;font-size:13px;line-height:1.4}
.fb-cookies p{flex:1 1 220px;margin:0}
.fb-cookies div{display:flex;gap:8px;margin-left:auto}
.fb-cookies button{min-height:40px;padding:0 16px;border-radius:10px;font-family:inherit;font-size:13px;font-weight:600;line-height:1;cursor:pointer}
.fb-cookies .r{background:transparent;color:#F5F5F3;border:1px solid #4A544C}
.fb-cookies .a{background:#F5F5F3;color:#111311;border:1px solid #F5F5F3}
.fb-cookies button:focus-visible{outline:2px solid #91E9B7;outline-offset:2px}
`;

/** LGPD notice, shown once until the person chooses. Plain DOM, outside the theme. */
function showConsentNotice() {
	if (readConsent() || document.querySelector('.fb-cookies')) return;
	const style = document.createElement('style');
	style.textContent = NOTICE_CSS;
	const box = document.createElement('div');
	box.className = 'fb-cookies';
	box.setAttribute('role', 'region');
	box.setAttribute('aria-label', 'Aviso de cookies');
	box.innerHTML =
		'<p>Usamos cookies para medir e melhorar nossos anúncios.</p>' +
		'<div><button type="button" class="r">Recusar</button><button type="button" class="a">Ok</button></div>';
	const padding = document.body.style.paddingBottom;
	const choose = (c: Consent) => {
		saveConsent(c);
		(window as Win).fbq?.('consent', c === 'recusado' ? 'revoke' : 'grant');
		box.remove();
		style.remove();
		document.body.style.paddingBottom = padding;
	};
	box.querySelector('.r')!.addEventListener('click', () => choose('recusado'));
	box.querySelector('.a')!.addEventListener('click', () => choose('aceito'));
	document.head.appendChild(style);
	document.body.appendChild(box);
	// Room below the form while the notice is open, so the send button can scroll
	// above it instead of hiding behind it.
	document.body.style.paddingBottom = `${box.offsetHeight + 24}px`;
}
