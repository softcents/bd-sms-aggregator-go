<script lang="ts">
	import { onMount } from 'svelte';
	import {
		displayValue,
		humanizeLabel,
		loadRowRecord,
		panelLabel,
		type RowPanel,
		type RowRecord
	} from '$lib/row-detail.js';

	let { panel, recordId }: { panel: RowPanel; recordId: string } = $props();

	let record = $state<RowRecord | null>(null);
	let ready = $state(false);

	onMount(() => {
		record = loadRowRecord(recordId);
		ready = true;
	});

	interface DetailRow {
		key: string;
		label: string;
		value: string;
		long: boolean;
	}

	const normalise = (value: string) => value.toLowerCase().replace(/[^a-z0-9]/g, '');

	let rows = $derived.by<DetailRow[]>(() => {
		if (!record) return [];
		const output: DetailRow[] = [];
		const seen = new Set<string>();

		const push = (key: string, label: string, value: string) => {
			const marker = normalise(key) || normalise(label);
			if (marker && seen.has(marker)) return;
			if (marker) seen.add(marker);
			output.push({
				key,
				label,
				value,
				long: value.length > 90 || value.includes('\n')
			});
		};

		// The rendered cells first: they carry the table's own formatting.
		const matched = new Set<string>();
		for (const field of record.fields) {
			const dataKey = record.data
				? Object.keys(record.data).find(
						(key) =>
							normalise(key) === normalise(field.label) ||
							normalise(humanizeLabel(key)) === normalise(field.label)
					)
				: undefined;
			if (dataKey) matched.add(dataKey);
			push(field.label, field.label, field.value);
		}

		// Then every field of the underlying record the table did not show.
		if (record.data) {
			for (const [key, value] of Object.entries(record.data)) {
				if (matched.has(key)) continue;
				if (normalise(key) === 'id' && value !== null && value !== undefined) {
					const alreadyShown = output.some((row) => row.key.toLowerCase() === 'id');
					if (alreadyShown) continue;
				}
				push(key, humanizeLabel(key), displayValue(value));
			}
		}

		return output;
	});

	let badges = $derived(
		rows.filter(
			(row) => /status|state|approval/i.test(row.key) && row.value !== '—' && row.value.length <= 30
		)
	);

	let links = $derived(record?.links ?? []);

	let payloadForCopy = $derived.by(() => {
		if (!record) return '';
		if (record.data) return JSON.stringify(record.data, null, 2);
		const flat: Record<string, string> = {};
		for (const field of record.fields) flat[field.label] = field.value;
		return JSON.stringify(flat, null, 2);
	});

	function badgeClass(value: string): string {
		const normalised = value.toLowerCase();
		if (/(delivered|approved|active|success|verified|completed|sent|paid|enabled|resolved)/.test(normalised)) {
			return 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900 dark:bg-emerald-950/40 dark:text-emerald-300';
		}
		if (/(failed|rejected|banned|inactive|suspended|error|declined|cancelled|disabled)/.test(normalised)) {
			return 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-300';
		}
		if (/(pending|processing|scheduled|review|awaiting|paused|queued)/.test(normalised)) {
			return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900 dark:bg-amber-950/40 dark:text-amber-300';
		}
		return 'border-gray-200 bg-gray-50 text-gray-700 dark:border-gray-700 dark:bg-gray-800/60 dark:text-gray-300';
	}

	function panelHome(): string {
		if (panel === 'superman') return '/superman';
		if (panel === 'sp') return '/sp';
		return '/';
	}

	function formattedDate(iso: string | undefined): string {
		if (!iso) return '';
		const parsed = new Date(iso);
		if (Number.isNaN(parsed.getTime())) return '';
		return parsed.toLocaleString('en-US', {
			year: 'numeric',
			month: 'short',
			day: '2-digit',
			hour: '2-digit',
			minute: '2-digit'
		});
	}
</script>

<svelte:head>
	<title>{record ? `${record.title} — Record` : 'Record'} — SMS Whiteinfo</title>
</svelte:head>

<div class="space-y-5 text-gray-900 dark:text-gray-100">
	<!-- Breadcrumb -->
	<div class="flex flex-wrap items-center gap-2 text-xs text-gray-500 dark:text-gray-400">
		<a
			href={record?.sourcePath ?? panelHome()}
			class="inline-flex items-center gap-1.5 font-semibold text-emerald-700 transition hover:underline dark:text-emerald-400"
		>
			<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
				<path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5 3 12m0 0 7.5-7.5M3 12h18" />
			</svg>
			{record ? `Back to ${record.sourceLabel}` : 'Back'}
		</a>
		<span class="rounded-full border border-gray-200 bg-gray-50 px-2 py-0.5 text-[11px] font-semibold uppercase tracking-wider text-gray-600 dark:border-gray-700 dark:bg-gray-800/70 dark:text-gray-300">
			{panelLabel(panel)}
		</span>
		{#if record?.tableLabel}
			<span class="hidden sm:inline">/</span>
			<span class="hidden truncate sm:inline">{record.tableLabel}</span>
		{/if}
	</div>

	{#if !ready}
		<div class="rounded-2xl bg-white p-10 text-center shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="mx-auto h-7 w-7 animate-spin rounded-full border-2 border-emerald-600 border-t-transparent"></div>
			<p class="mt-3 text-xs text-gray-500">Preparing record…</p>
		</div>
	{:else if !record}
		<div class="rounded-2xl bg-white p-8 text-center shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-gray-100 text-gray-400 dark:bg-gray-800">
				<svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke-width="1.6" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 0 0-3.375-3.375h-1.5A1.125 1.125 0 0 1 13.5 7.125v-1.5A3.375 3.375 0 0 0 10.125 2.25H8.25m2.25 0H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 0 0-9-9Z" />
				</svg>
			</div>
			<h1 class="mt-3 text-base font-bold text-gray-900 dark:text-white">Record summary not in this tab</h1>
			<p class="mx-auto mt-1 max-w-md text-xs text-gray-500 dark:text-gray-400">
				Row summaries are kept in the tab the table was opened in. Return to the list and select the row again to open it here.
			</p>
			<a
				href={panelHome()}
				class="mt-4 inline-block text-xs font-semibold text-emerald-700 transition hover:underline dark:text-emerald-400"
			>
				Go to dashboard
			</a>
		</div>
	{:else}
		<!-- Record header -->
		<div class="rounded-2xl bg-white p-5 shadow-xs ring-1 ring-gray-950/5 sm:p-6 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
				<div class="min-w-0">
					<div class="flex flex-wrap items-center gap-2">
						<h1 class="min-w-0 text-xl font-bold tracking-tight break-words text-gray-950 sm:text-2xl dark:text-white">
							{record.title}
						</h1>
						{#if record.data && record.data.id !== null && record.data.id !== undefined}
							<span class="rounded-md bg-gray-100 px-2 py-0.5 font-mono text-[11px] font-bold text-gray-600 dark:bg-gray-800 dark:text-gray-300">
								ID #{record.data.id}
							</span>
						{/if}
						{#each badges as badge (badge.key)}
							<span class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-[11px] font-semibold {badgeClass(badge.value)}">
								{badge.label}: {badge.value}
							</span>
						{/each}
					</div>
					<p class="mt-1.5 text-xs text-gray-500 dark:text-gray-400">
						{record.subtitle}
					</p>
					<p class="mt-1 text-[11px] text-gray-400 dark:text-gray-500">
						{rows.length} fields captured {formattedDate(record.capturedAt) ? `· ${formattedDate(record.capturedAt)}` : ''}
					</p>
				</div>

			</div>
		</div>

		<!-- All record information -->
		<div class="rounded-2xl bg-white shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between border-b border-gray-100 px-5 py-3.5 dark:border-gray-800">
				<div>
					<h2 class="text-sm font-bold text-gray-900 dark:text-white">Record Information</h2>
					<p class="text-[11px] text-gray-500 dark:text-gray-400">Everything stored for this record, including fields the table does not display.</p>
				</div>
				<span class="hidden rounded-full border border-gray-200 bg-gray-50 px-2 py-0.5 font-mono text-[10px] font-semibold text-gray-500 sm:inline dark:border-gray-700 dark:bg-gray-800 dark:text-gray-400">
					{rows.length} fields
				</span>
			</div>

			{#if rows.length === 0}
				<p class="px-5 py-10 text-center text-xs text-gray-500">No fields were captured for this row.</p>
			{:else}
				<dl class="grid grid-cols-1 gap-px bg-gray-100 sm:grid-cols-2 xl:grid-cols-3 dark:bg-gray-800">
					{#each rows as row (row.key + row.label)}
						<div class="bg-white px-5 py-3.5 dark:bg-gray-900 {row.long ? 'sm:col-span-2 xl:col-span-3' : ''}">
							<dt class="text-[10px] font-bold uppercase tracking-wider text-gray-400 dark:text-gray-500">{row.label}</dt>
							<dd class="mt-1 text-xs font-medium break-words text-gray-900 dark:text-gray-100 {row.long ? 'whitespace-pre-wrap font-mono text-[11px] leading-relaxed' : ''}">
								{#if /status|state|approval/i.test(row.key) && row.value !== '—' && row.value.length <= 30}
									<span class="inline-flex items-center rounded-full border px-2 py-0.5 text-[11px] font-semibold {badgeClass(row.value)}">{row.value}</span>
								{:else}
									{row.value}
								{/if}
							</dd>
						</div>
					{/each}
				</dl>
			{/if}
		</div>

		<!-- Links and attachments found in the row -->
		{#if links.length > 0}
			<div class="rounded-2xl bg-white p-5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
				<h2 class="text-sm font-bold text-gray-900 dark:text-white">Links &amp; Attachments</h2>
				<ul class="mt-3 space-y-2">
					{#each links as link (link.href)}
						<li>
							<a
								href={link.href}
								target="_blank"
								rel="noreferrer"
								class="inline-flex max-w-full items-center gap-1.5 text-xs font-semibold break-all text-emerald-700 hover:underline dark:text-emerald-400"
							>
								<svg class="h-3.5 w-3.5 shrink-0" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
									<path stroke-linecap="round" stroke-linejoin="round" d="M13.5 6H5.25A2.25 2.25 0 0 0 3 8.25v10.5A2.25 2.25 0 0 0 5.25 21h10.5A2.25 2.25 0 0 0 18 18.75V10.5m-10.5 6L21 3m0 0h-5.25M21 3v5.25" />
								</svg>
								{link.label}
							</a>
						</li>
					{/each}
				</ul>
			</div>
		{/if}

		<!-- Raw payload -->
		{#if record.data}
			<div class="rounded-2xl bg-white shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
				<div class="flex items-center justify-between border-b border-gray-100 px-5 py-3.5 dark:border-gray-800">
					<h2 class="text-sm font-bold text-gray-900 dark:text-white">Original Record Payload</h2>
					<span class="font-mono text-[10px] text-gray-400">{record.tableLabel}</span>
				</div>
				<div class="overflow-x-auto p-5">
					<pre class="max-h-[28rem] overflow-auto rounded-xl bg-gray-950 p-4 font-mono text-[11px] leading-relaxed text-gray-100">{payloadForCopy}</pre>
				</div>
			</div>
		{/if}
	{/if}
</div>
