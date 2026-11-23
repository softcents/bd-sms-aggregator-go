/**
 * Table row → record detail routing.
 *
 * Every table row in the app opens a dynamic detail page. A click is captured
 * once, at the document level (see `TableRowLinks.svelte`), and the row is
 * snapshotted from the DOM plus, when the table provides it, from a
 * `data-record` JSON payload on the row. The snapshot is stored in
 * `sessionStorage` under a short id, so the detail route only needs to carry
 * that id in the URL.
 */

export type RowPanel = 'superman' | 'sp' | 'customer';

export interface RowField {
	label: string;
	value: string;
}

export interface RowLink {
	label: string;
	href: string;
}

export interface RowRecord {
	id: string;
	panel: RowPanel;
	/** Headline for the record, derived from its most identifying value. */
	title: string;
	subtitle: string;
	sourcePath: string;
	sourceLabel: string;
	tableLabel: string;
	fields: RowField[];
	/** Full object behind the row, when the table could provide it. */
	data: Record<string, unknown> | null;
	links: RowLink[];
	capturedAt: string;
}

export interface RowCapture {
	panel: RowPanel;
	title: string;
	subtitle: string;
	sourcePath: string;
	sourceLabel: string;
	tableLabel: string;
	fields: RowField[];
	data: Record<string, unknown> | null;
	links: RowLink[];
}

const STORAGE_PREFIX = 'sms_row_record:';
const MAX_SNAPSHOTS = 40;
const MAX_PAYLOAD = 250_000;

const memory = new Map<string, RowRecord>();

const PANEL_LABELS: Record<RowPanel, string> = {
	superman: 'Superman Admin',
	sp: 'SP Reseller',
	customer: 'Customer Portal'
};

const TITLE_KEYS = [
	'name',
	'full_name',
	'customer_name',
	'customer',
	'business_name',
	'title',
	'subject',
	'sender_id',
	'sender',
	'gateway_name',
	'gateway',
	'provider',
	'recipient',
	'to',
	'email',
	'username',
	'phone',
	'code',
	'slug',
	'label'
];

const TITLE_LABEL = /name|title|customer|sender|recipient|subject|email|gateway|provider|operator|plan|country|route/i;

export function panelLabel(panel: RowPanel): string {
	return PANEL_LABELS[panel] ?? PANEL_LABELS.customer;
}

export function panelFromPath(pathname: string): RowPanel {
	if (pathname.startsWith('/superman')) return 'superman';
	if (pathname.startsWith('/sp')) return 'sp';
	return 'customer';
}

export function recordPath(panel: RowPanel, id: string): string {
	if (panel === 'superman') return `/superman/record/${id}`;
	if (panel === 'sp') return `/sp/record/${id}`;
	return `/customer/record/${id}`;
}

/** `business_name` → `Business Name`, `api_key` → `API Key`. */
export function humanizeLabel(key: string): string {
	const spaced = key
		.replace(/([a-z0-9])([A-Z])/g, '$1 $2')
		.replace(/[_.-]+/g, ' ')
		.trim();
	const words = spaced.split(/\s+/).filter(Boolean).map((word) => {
		const lower = word.toLowerCase();
		if (['id', 'url', 'ip', 'sms', 'kyc', 'api', 'dlr', 'sp', 'bdt', 'cdn', 'uid', 'otp'].includes(lower)) {
			return lower.toUpperCase();
		}
		if (lower === 'dob') return 'Date of Birth';
		return lower.charAt(0).toUpperCase() + lower.slice(1);
	});
	return words.join(' ') || key;
}

/** Renders any JSON value as readable text, keeping nested data intact. */
export function displayValue(value: unknown): string {
	if (value === null || value === undefined || value === '') return '—';
	if (typeof value === 'boolean') return value ? 'Yes' : 'No';
	if (typeof value === 'number') return Number.isFinite(value) ? String(value) : '—';
	if (typeof value === 'string') return value;
	try {
		return JSON.stringify(value, null, 2);
	} catch {
		return String(value);
	}
}

/**
 * Serialises a row object for `data-record`. Components pass this straight to
 * the attribute; `undefined` means "no payload", and the DOM snapshot is used.
 */
export function rowDetailAttr(row: unknown): string | undefined {
	if (!row || typeof row !== 'object') return undefined;
	try {
		const json = JSON.stringify(row);
		if (!json || json === '{}' || json === 'null' || json.length > MAX_PAYLOAD) return undefined;
		return json;
	} catch {
		return undefined;
	}
}

function newId(): string {
	const random = Math.random().toString(36).slice(2, 8);
	return `r${Date.now().toString(36)}${random}`;
}

function prune(storage: Storage) {
	const keys: string[] = [];
	for (let i = 0; i < storage.length; i += 1) {
		const key = storage.key(i);
		if (key && key.startsWith(STORAGE_PREFIX)) keys.push(key);
	}
	if (keys.length <= MAX_SNAPSHOTS) return;

	const withTime = keys
		.map((key) => {
			try {
				const parsed = JSON.parse(storage.getItem(key) ?? '{}') as RowRecord;
				return { key, time: new Date(parsed.capturedAt ?? 0).getTime() || 0 };
			} catch {
				return { key, time: 0 };
			}
		})
		.sort((a, b) => a.time - b.time);

	withTime.slice(0, withTime.length - MAX_SNAPSHOTS).forEach(({ key }) => storage.removeItem(key));
}

export function saveRowRecord(capture: RowCapture): RowRecord {
	const record: RowRecord = {
		...capture,
		id: newId(),
		capturedAt: new Date().toISOString()
	};
	memory.set(record.id, record);
	try {
		const storage = window.sessionStorage;
		storage.setItem(STORAGE_PREFIX + record.id, JSON.stringify(record));
		prune(storage);
	} catch {
		// Storage can be unavailable in privacy-restricted contexts; the
		// in-memory map still serves the current navigation.
	}
	return record;
}

export function loadRowRecord(id: string): RowRecord | null {
	const cached = memory.get(id);
	if (cached) return cached;
	try {
		const raw = window.sessionStorage.getItem(STORAGE_PREFIX + id);
		if (!raw) return null;
		const parsed = JSON.parse(raw) as RowRecord;
		if (!parsed || typeof parsed !== 'object' || typeof parsed.id !== 'string') return null;
		memory.set(id, parsed);
		return parsed;
	} catch {
		return null;
	}
}

function textOf(node: Element | null | undefined): string {
	if (!node) return '';
	return (node.textContent ?? '').replace(/\s+/g, ' ').trim();
}

function normalise(value: string): string {
	return value.toLowerCase().replace(/[^a-z0-9]/g, '');
}

function pageHeading(): string {
	const heading = document.querySelector('main h1') ?? document.querySelector('h1');
	const text = textOf(heading);
	if (text) return text;
	return document.title.replace(/\s*[—–-]\s*SMS.*$/i, '').trim() || 'Records';
}

function nearestHeading(table: HTMLTableElement, fallback: string): string {
	const caption = table.querySelector('caption');
	if (textOf(caption)) return textOf(caption);

	let node: Element | null = table.parentElement;
	for (let depth = 0; node && depth < 6; depth += 1, node = node.parentElement) {
		const candidates = Array.from(
			node.querySelectorAll(
				':scope > h1, :scope > h2, :scope > h3, :scope > header > h1, :scope > header > h2, :scope > header > h3, :scope > div > h2, :scope > div > h3'
			)
		)
			.map((element) => textOf(element))
			.filter((text) => text.length > 0 && text.length <= 90);
		if (candidates.length > 0) return candidates[0];
	}
	return fallback;
}

function pickTitle(data: Record<string, unknown> | null, fields: RowField[]): string {
	if (data) {
		for (const key of TITLE_KEYS) {
			const value = data[key];
			if (typeof value === 'string' && value.trim()) return value.trim();
			if (typeof value === 'number') return String(value);
		}
	}
	const field = fields.find((entry) => TITLE_LABEL.test(entry.label) && entry.value !== '—');
	if (field) return field.value;
	const first = fields.find((entry) => entry.value !== '—');
	if (first) return first.value;
	return data && data.id !== undefined ? `Record #${String(data.id)}` : 'Record';
}

function collectLinks(row: HTMLTableRowElement): RowLink[] {
	const links: RowLink[] = [];
	row.querySelectorAll('a[href]').forEach((anchor) => {
		const raw = anchor.getAttribute('href') ?? '';
		if (!raw || raw === '#' || raw.startsWith('javascript:')) return;
		let href = raw;
		try {
			href = new URL(raw, window.location.origin).href;
		} catch {
			return;
		}
		const label = textOf(anchor) || anchor.getAttribute('aria-label') || href;
		if (links.some((entry) => entry.href === href)) return;
		links.push({ label, href });
	});
	return links;
}

function parseData(row: HTMLTableRowElement): Record<string, unknown> | null {
	const raw = row.dataset.record;
	if (!raw) return null;
	try {
		const parsed = JSON.parse(raw) as unknown;
		if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
			return parsed as Record<string, unknown>;
		}
	} catch {
		return null;
	}
	return null;
}

/**
 * Reads everything a rendered row exposes: column headers + cell text, any
 * `data-record` payload, and the links or images inside the row.
 */
export function captureRow(row: HTMLTableRowElement): Omit<RowCapture, 'panel'> {
	const table = row.closest('table') as HTMLTableElement | null;
	const headerRow = table?.querySelector('thead tr:last-child') ?? table?.querySelector('thead tr') ?? null;
	const headers = headerRow
		? Array.from(headerRow.querySelectorAll('th')).map((cell) => textOf(cell))
		: [];

	const cells = Array.from(row.children).filter((child) => child.tagName === 'TD') as HTMLTableCellElement[];
	const fields: RowField[] = [];

	cells.forEach((cell, index) => {
		const value = textOf(cell);
		if (!value) return;
		const header = headers[index] ?? '';
		// Trailing actions cells have no header and hold only icon buttons.
		if (!header && cell.querySelector('button, a, svg') && !cell.querySelector('span, div')) return;
		fields.push({ label: header || `Field ${index + 1}`, value });
	});

	const data = parseData(row);
	const sourceLabel = pageHeading();
	const tableLabel = table ? nearestHeading(table, sourceLabel) : sourceLabel;
	const title = pickTitle(data, fields);
	const subtitle = tableLabel === sourceLabel ? sourceLabel : `${tableLabel} · ${sourceLabel}`;

	return {
		title,
		subtitle,
		sourcePath: window.location.pathname + window.location.search,
		sourceLabel,
		tableLabel,
		fields,
		data,
		links: collectLinks(row)
	};
}
