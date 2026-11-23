<script lang="ts">
	import { onMount } from 'svelte';
	import { supermanApi } from '$lib/superman-api.js';
	import Pagination from '$lib/components/common/Pagination.svelte';
	import { exportToExcel, exportToPDF, type ExportColumn } from '$lib/utils/export.js';

	interface ProviderReportRow {
		id: number;
		name: string;
		driver: string;
		total_messages: number;
		batches_count: number;
		sent_count: number;
		delivered_count: number;
		failed_count: number;
		revenue: number;
		operator_cost: number;
		dipping_cost: number;
		total_expenditure: number;
		profit: number;
		provider_balance: string | null;
		health_status: string;
		is_enabled: boolean;
	}

	interface ProviderReportSummary {
		gateway_count: number;
		total_messages: number;
		batches_count: number;
		sent_count: number;
		delivered_count: number;
		failed_count: number;
		delivery_rate: number;
		total_revenue: number;
		total_operator_cost: number;
		total_dipping_cost: number;
		total_expenditure: number;
		total_profit: number;
		margin_rate: number;
	}

	interface GatewayOpt {
		id: number;
		name: string;
	}

	const emptySummary: ProviderReportSummary = {
		gateway_count: 0,
		total_messages: 0,
		batches_count: 0,
		sent_count: 0,
		delivered_count: 0,
		failed_count: 0,
		delivery_rate: 0,
		total_revenue: 0,
		total_operator_cost: 0,
		total_dipping_cost: 0,
		total_expenditure: 0,
		total_profit: 0,
		margin_rate: 0
	};

	const DRIVER_META: Record<string, { label: string; icon?: string }> = {
		infozillion: { label: 'Infozillion', icon: '/images/brands/infozillion.svg' },
		anbernet: { label: 'Anbernet', icon: '/images/brands/anbernet.svg' },
		revesms: { label: 'ReveSMS', icon: '/images/brands/revesms.svg' },
		qsms: { label: 'QSMS' },
		log: { label: 'Log' }
	};

	let rows = $state<ProviderReportRow[]>([]);
	let summary = $state<ProviderReportSummary>({ ...emptySummary });
	let gateways = $state<GatewayOpt[]>([]);

	let loading = $state(true);
	let error = $state<string | null>(null);
	let exporting = $state<'excel' | 'pdf' | null>(null);

	// Filters
	let gatewayId = $state('');
	let fromDate = $state('');
	let toDate = $state('');
	let search = $state('');

	// Sorting & Pagination
	let sortKey = $state('total_messages');
	let sortDir = $state<'asc' | 'desc'>('desc');
	let currentPage = $state(1);
	let perPage = $state(25);
	let total = $state(0);

	// Toggleable columns menu (matches Filament column manager button)
	let showColumnsMenu = $state(false);
	let visibleCols = $state({
		provider_balance: true,
		health_status: true,
		is_enabled: true
	});

	let requestSeq = 0;
	let searchTimer: ReturnType<typeof setTimeout> | undefined;

	function driverInfo(driver: string): { label: string; icon?: string } {
		const key = String(driver ?? '').toLowerCase();
		if (DRIVER_META[key]) return DRIVER_META[key];
		const label = key ? key.charAt(0).toUpperCase() + key.slice(1) : 'Unknown';
		return { label };
	}

	function buildParams(): URLSearchParams {
		const params = new URLSearchParams();
		if (gatewayId) params.set('gateway_id', gatewayId);
		if (fromDate) params.set('from', fromDate);
		if (toDate) params.set('to', toDate);
		if (search.trim()) params.set('search', search.trim());
		params.set('sort', sortKey);
		params.set('dir', sortDir);
		return params;
	}

	async function loadOptions() {
		try {
			const res = await supermanApi.get<{ data: { gateways: GatewayOpt[] } }>(
				'/api/v1/superman/reports/provider/options'
			);
			gateways = res.data?.gateways ?? [];
		} catch {
			// Dropdown falls back gracefully.
		}
	}

	async function loadReport(targetPage = currentPage) {
		const seq = ++requestSeq;
		currentPage = targetPage;
		loading = true;
		error = null;
		try {
			const params = buildParams();
			params.set('page', String(targetPage));
			params.set('per_page', String(perPage));
			const res = await supermanApi.get<{
				data: ProviderReportRow[];
				summary?: ProviderReportSummary;
				meta?: { page: number; per_page: number; total: number };
			}>(`/api/v1/superman/reports/provider?${params.toString()}`);

			if (seq !== requestSeq) return;
			rows = res.data ?? [];
			summary = res.summary ?? { ...emptySummary };
			total = res.meta?.total ?? rows.length;
		} catch (err: unknown) {
			if (seq !== requestSeq) return;
			error = err instanceof Error ? err.message : 'Failed to load provider reports.';
			rows = [];
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function debouncedSearch() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => void loadReport(1), 320);
	}

	function resetFilters() {
		gatewayId = '';
		fromDate = '';
		toDate = '';
		search = '';
		void loadReport(1);
	}

	function toggleSort(key: string) {
		if (sortKey === key) {
			sortDir = sortDir === 'asc' ? 'desc' : 'asc';
		} else {
			sortKey = key;
			sortDir = key === 'name' || key === 'driver' ? 'asc' : 'desc';
		}
		void loadReport(1);
	}

	function fmtInt(n?: number | null): string {
		return Math.round(Number(n ?? 0)).toLocaleString('en-US');
	}

	function fmtNum(n?: number | null): string {
		const v = Number(n ?? 0);
		return (Number.isNaN(v) ? 0 : v).toLocaleString('en-US', {
			minimumFractionDigits: 2,
			maximumFractionDigits: 2
		});
	}

	function fmtBDT(n?: number | null): string {
		return `BDT ${fmtNum(n)}`;
	}

	function fmtLongDate(iso: string): string {
		const d = new Date(`${iso}T00:00:00`);
		if (Number.isNaN(d.getTime())) return iso;
		return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
	}

	let timeframeLabel = $derived.by(() => {
		if (fromDate && toDate) {
			if (fromDate === toDate) return `Showing data for ${fmtLongDate(fromDate)}`;
			return `Showing data from ${fmtLongDate(fromDate)} to ${fmtLongDate(toDate)}`;
		}
		if (fromDate) return `Showing data since ${fmtLongDate(fromDate)}`;
		if (toDate) return `Showing data up to ${fmtLongDate(toDate)}`;
		return 'Showing all-time cumulative data (Default)';
	});

	function healthClasses(value?: string | null): string {
		switch ((value ?? '').toLowerCase()) {
			case 'healthy':
				return 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300';
			case 'down':
				return 'border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-800/60 dark:bg-rose-950/40 dark:text-rose-300';
			default:
				return 'border-gray-200 bg-gray-100 text-gray-600 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-400';
		}
	}

	interface ExportRow {
		name: string;
		driver: string;
		total_messages: number;
		batches_count: number;
		sent_count: number;
		delivered_count: number;
		failed_count: number;
		revenue: string;
		operator_cost: string;
		dipping_cost: string;
		total_expenditure: string;
		profit: string;
		health_status: string;
		is_enabled: string;
	}

	const exportColumns: ExportColumn<ExportRow>[] = [
		{ header: 'Provider / Gateway', key: 'name' },
		{ header: 'Driver', key: 'driver' },
		{ header: 'Total SMS', key: 'total_messages' },
		{ header: 'Bulk Batches', key: 'batches_count' },
		{ header: 'Dispatched', key: 'sent_count' },
		{ header: 'Delivered', key: 'delivered_count' },
		{ header: 'Failed', key: 'failed_count' },
		{ header: 'Customer Spend (BDT)', key: 'revenue' },
		{ header: 'Gateway Cost (BDT)', key: 'operator_cost' },
		{ header: 'Dipping Cost (BDT)', key: 'dipping_cost' },
		{ header: 'Total Expenditure (BDT)', key: 'total_expenditure' },
		{ header: 'Profit / Margin (BDT)', key: 'profit' },
		{ header: 'Health', key: 'health_status' },
		{ header: 'Enabled', key: 'is_enabled' }
	];

	async function runExport(kind: 'excel' | 'pdf') {
		if (exporting) return;
		exporting = kind;
		error = null;
		try {
			const params = buildParams();
			params.set('export', '1');
			const res = await supermanApi.get<{
				data: ProviderReportRow[];
				summary?: ProviderReportSummary;
			}>(`/api/v1/superman/reports/provider?${params.toString()}`);

			const data = res.data ?? [];
			const sum = res.summary ?? summary;
			if (data.length === 0) {
				error = 'No records available to export.';
				return;
			}

			const exportRows: ExportRow[] = data.map((r) => ({
				name: r.name,
				driver: driverInfo(r.driver).label,
				total_messages: r.total_messages,
				batches_count: r.batches_count,
				sent_count: r.sent_count,
				delivered_count: r.delivered_count,
				failed_count: r.failed_count,
				revenue: Number(r.revenue || 0).toFixed(2),
				operator_cost: Number(r.operator_cost || 0).toFixed(2),
				dipping_cost: Number(r.dipping_cost || 0).toFixed(2),
				total_expenditure: Number(r.total_expenditure || 0).toFixed(2),
				profit: Number(r.profit || 0).toFixed(2),
				health_status: r.health_status || 'Unknown',
				is_enabled: r.is_enabled ? 'Yes' : 'No'
			}));

			exportRows.push({
				name: 'TOTAL',
				driver: '—',
				total_messages: sum.total_messages,
				batches_count: sum.batches_count,
				sent_count: sum.sent_count,
				delivered_count: sum.delivered_count,
				failed_count: sum.failed_count,
				revenue: Number(sum.total_revenue || 0).toFixed(2),
				operator_cost: Number(sum.total_operator_cost || 0).toFixed(2),
				dipping_cost: Number(sum.total_dipping_cost || 0).toFixed(2),
				total_expenditure: Number(sum.total_expenditure || 0).toFixed(2),
				profit: Number(sum.total_profit || 0).toFixed(2),
				health_status: '—',
				is_enabled: '—'
			});

			const opts = {
				title: 'Provider Reports',
				filterSummary: timeframeLabel,
				summary: [
					{ label: 'Gateways', value: fmtInt(sum.gateway_count) },
					{ label: 'Total SMS', value: fmtInt(sum.total_messages) },
					{ label: 'Delivered', value: `${fmtInt(sum.delivered_count)} (${sum.delivery_rate}%)` },
					{ label: 'Customer Spend', value: fmtBDT(sum.total_revenue) },
					{ label: 'Total Expenditure', value: fmtBDT(sum.total_expenditure) },
					{ label: 'Net Margin', value: `${fmtBDT(sum.total_profit)} (${sum.margin_rate}%)` }
				]
			};

			if (kind === 'excel') {
				exportToExcel(exportColumns, exportRows, opts);
			} else {
				exportToPDF(exportColumns, exportRows, opts);
			}
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Export failed.';
		} finally {
			exporting = null;
		}
	}

	let extraVisibleColCount = $derived(
		(visibleCols.provider_balance ? 1 : 0) +
			(visibleCols.health_status ? 1 : 0) +
			(visibleCols.is_enabled ? 1 : 0)
	);

	onMount(() => {
		void loadOptions();
		void loadReport(1);
		return () => {
			clearTimeout(searchTimer);
		};
	});
</script>

<svelte:window onclick={() => (showColumnsMenu = false)} />

<svelte:head>
	<title>Provider Reports — Superman Administrator</title>
</svelte:head>

<div class="space-y-6">
	<!-- Page Header -->
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<h1 class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Provider Reports</h1>
		<div class="flex items-center gap-2">
			<button
				type="button"
				onclick={() => void runExport('excel')}
				disabled={exporting !== null}
				class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-500 bg-white px-3 py-2 text-xs font-semibold text-emerald-700 shadow-xs transition hover:bg-emerald-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-emerald-600 dark:bg-gray-900 dark:text-emerald-400 dark:hover:bg-emerald-950/40"
			>
				<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.6" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5M16.5 12 12 16.5m0 0L7.5 12m4.5 4.5V3" />
				</svg>
				{exporting === 'excel' ? 'Exporting…' : 'Export Excel'}
			</button>
			<button
				type="button"
				onclick={() => void runExport('pdf')}
				disabled={exporting !== null}
				class="inline-flex items-center gap-1.5 rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs font-semibold text-gray-700 shadow-xs transition hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:hover:bg-gray-800"
			>
				<svg class="h-4 w-4 text-gray-500" fill="none" viewBox="0 0 24 24" stroke-width="1.6" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 0 0-3.375-3.375h-1.5A1.125 1.125 0 0 1 13.5 7.125v-1.5A3.375 3.375 0 0 0 10.125 2.25H8.25m2.25 0H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 0 0-9-9Z" />
				</svg>
				{exporting === 'pdf' ? 'Exporting…' : 'Export PDF'}
			</button>
		</div>
	</div>

	<!-- Main Table Card -->
	<div class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-xs dark:border-gray-800 dark:bg-gray-900">
		<!-- Above-Content Filters Section -->
		<div class="border-b border-gray-100 p-4 dark:border-gray-800">
			<div class="mb-3 flex items-center justify-between">
				<h3 class="text-sm font-semibold text-gray-900 dark:text-white">Filters</h3>
				<button
					type="button"
					onclick={resetFilters}
					class="text-xs font-semibold text-rose-600 hover:text-rose-700 hover:underline dark:text-rose-400"
				>
					Reset
				</button>
			</div>

			<div class="grid grid-cols-1 gap-4 md:grid-cols-3">
				<div>
					<label for="prov-gateway" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
						Provider / Gateway
					</label>
					<select
						id="prov-gateway"
						bind:value={gatewayId}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-3 py-2 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					>
						<option value="">All Gateways</option>
						{#each gateways as g}
							<option value={String(g.id)}>{g.name}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="prov-from" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
						From Date
					</label>
					<input
						id="prov-from"
						type="date"
						bind:value={fromDate}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-3 py-1.5 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					/>
				</div>

				<div>
					<label for="prov-to" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
						To Date
					</label>
					<input
						id="prov-to"
						type="date"
						bind:value={toDate}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-3 py-1.5 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					/>
				</div>
			</div>
		</div>

		<!-- Search & Column Visibility Toolbar -->
		<div class="flex items-center justify-end gap-2 border-b border-gray-100 px-4 py-3 dark:border-gray-800">
			<div class="relative w-full sm:w-64">
				<svg class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="m21 21-4.35-4.35M17 10.5a6.5 6.5 0 1 1-13 0 6.5 6.5 0 0 1 13 0Z" />
				</svg>
				<input
					type="search"
					bind:value={search}
					oninput={debouncedSearch}
					placeholder="Search"
					aria-label="Search providers"
					class="w-full rounded-lg border border-gray-200 bg-white py-1.5 pl-9 pr-3 text-xs text-gray-800 outline-none placeholder:text-gray-400 focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
				/>
			</div>

			<!-- Toggle Columns Popover Button -->
			<div class="relative" onclick={(e) => e.stopPropagation()}>
				<button
					type="button"
					onclick={() => (showColumnsMenu = !showColumnsMenu)}
					class="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-500 hover:bg-gray-50 hover:text-gray-800 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-400 dark:hover:text-gray-200"
					title="Toggle columns"
					aria-label="Toggle columns"
				>
					<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M9 4.5v15m6-15v15m-10.875 0h15.75c.621 0 1.125-.504 1.125-1.125V5.625c0-.621-.504-1.125-1.125-1.125H4.125C3.504 4.5 3 5.004 3 5.625v12.75c0 .621.504 1.125 1.125 1.125Z" />
					</svg>
				</button>

				{#if showColumnsMenu}
					<div class="absolute right-0 z-30 mt-2 w-48 rounded-xl border border-gray-200 bg-white p-3 shadow-xl dark:border-gray-700 dark:bg-gray-800">
						<div class="mb-2 text-[11px] font-semibold uppercase tracking-wider text-gray-500 dark:text-gray-400">
							Toggle Columns
						</div>
						<div class="space-y-2 text-xs text-gray-700 dark:text-gray-200">
							<label class="flex cursor-pointer items-center gap-2">
								<input type="checkbox" bind:checked={visibleCols.provider_balance} class="rounded border-gray-300 text-emerald-600 focus:ring-emerald-500" />
								<span>Provider Balance</span>
							</label>
							<label class="flex cursor-pointer items-center gap-2">
								<input type="checkbox" bind:checked={visibleCols.health_status} class="rounded border-gray-300 text-emerald-600 focus:ring-emerald-500" />
								<span>Health</span>
							</label>
							<label class="flex cursor-pointer items-center gap-2">
								<input type="checkbox" bind:checked={visibleCols.is_enabled} class="rounded border-gray-300 text-emerald-600 focus:ring-emerald-500" />
								<span>Enabled</span>
							</label>
						</div>
					</div>
				{/if}
			</div>
		</div>

		<!-- Active Filter Indicators (when gateway / dates applied) -->
		{#if gatewayId || fromDate || toDate}
			<div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-100 bg-gray-50/50 px-4 py-2 dark:border-gray-800 dark:bg-gray-800/30">
				<div class="flex flex-wrap items-center gap-2">
					<span class="text-xs font-medium text-gray-600 dark:text-gray-400">Active filters</span>
					{#if gatewayId}
						{@const g = gateways.find((item) => String(item.id) === String(gatewayId))}
						<span class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300">
							Provider / Gateway: {g?.name ?? gatewayId}
							<button type="button" onclick={() => { gatewayId = ''; void loadReport(1); }} class="ml-0.5">×</button>
						</span>
					{/if}
					{#if fromDate}
						<span class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300">
							From: {fmtLongDate(fromDate)}
							<button type="button" onclick={() => { fromDate = ''; void loadReport(1); }} class="ml-0.5">×</button>
						</span>
					{/if}
					{#if toDate}
						<span class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300">
							To: {fmtLongDate(toDate)}
							<button type="button" onclick={() => { toDate = ''; void loadReport(1); }} class="ml-0.5">×</button>
						</span>
					{/if}
				</div>
				<button type="button" onclick={resetFilters} class="text-xs text-gray-400 hover:text-gray-700" aria-label="Clear filters">✕</button>
			</div>
		{/if}

		{#if error}
			<div class="border-b border-rose-100 bg-rose-50 px-4 py-2.5 text-xs text-rose-700 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-300">
				{error}
			</div>
		{/if}

		<!-- Provider Data Table -->
		<div class="overflow-x-auto">
			<table class="w-full text-left text-[13px] text-gray-700 dark:text-gray-300">
				<thead>
					<tr class="border-b border-gray-200 bg-gray-50/70 text-[10px] font-bold uppercase tracking-wider text-gray-500 dark:border-gray-800 dark:bg-gray-800/50 dark:text-gray-400">
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3" onclick={() => toggleSort('name')}>
							Provider / Gateway <span class="ml-0.5 text-gray-400">{sortKey === 'name' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3" onclick={() => toggleSort('driver')}>
							Driver <span class="ml-0.5 text-gray-400">{sortKey === 'driver' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('total_messages')}>
							Total SMS <span class="ml-0.5 text-gray-400">{sortKey === 'total_messages' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('batches_count')}>
							Bulk Batches <span class="ml-0.5 text-gray-400">{sortKey === 'batches_count' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('sent_count')}>
							Dispatched <span class="ml-0.5 text-gray-400">{sortKey === 'sent_count' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('delivered_count')}>
							Delivered <span class="ml-0.5 text-gray-400">{sortKey === 'delivered_count' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('failed_count')}>
							Failed <span class="ml-0.5 text-gray-400">{sortKey === 'failed_count' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('revenue')}>
							Customer Spend <span class="ml-0.5 text-gray-400">{sortKey === 'revenue' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('operator_cost')}>
							Gateway Cost <span class="ml-0.5 text-gray-400">{sortKey === 'operator_cost' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('dipping_cost')}>
							Dipping Cost <span class="ml-0.5 text-gray-400">{sortKey === 'dipping_cost' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('total_expenditure')}>
							Total Expenditure <span class="ml-0.5 text-gray-400">{sortKey === 'total_expenditure' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('profit')}>
							Profit / Margin <span class="ml-0.5 text-gray-400">{sortKey === 'profit' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						{#if visibleCols.provider_balance}
							<th class="whitespace-nowrap px-4 py-3 text-right">Provider Balance</th>
						{/if}
						{#if visibleCols.health_status}
							<th class="whitespace-nowrap px-4 py-3">Health</th>
						{/if}
						{#if visibleCols.is_enabled}
							<th class="whitespace-nowrap px-4 py-3">Enabled</th>
						{/if}
					</tr>
				</thead>

				<tbody class="divide-y divide-gray-100 dark:divide-gray-800 {loading ? 'opacity-60' : ''}">
					{#if loading && rows.length === 0}
						<tr>
							<td colspan={12 + extraVisibleColCount} class="px-4 py-16 text-center text-xs text-gray-500">
								Loading provider reports…
							</td>
						</tr>
					{:else if rows.length === 0}
						<tr>
							<td colspan={12 + extraVisibleColCount} class="px-4 py-16 text-center text-xs text-gray-500">
								No provider gateways found.
							</td>
						</tr>
					{:else}
						{#each rows as row, idx (row.id)}
							{@const drv = driverInfo(row.driver)}
							<tr class="transition-colors hover:bg-gray-50/70 dark:hover:bg-gray-800/30 {idx % 2 === 1 ? 'bg-gray-50/35 dark:bg-gray-800/15' : ''}">
								<td class="whitespace-nowrap px-4 py-3.5 font-semibold text-gray-950 dark:text-white">
									{row.name}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5">
									<span class="inline-flex items-center gap-1.5 rounded-md border border-emerald-200/80 bg-emerald-50/70 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300">
										{#if drv.icon}
											<img src={drv.icon} alt={drv.label} class="h-3.5 w-3.5 object-contain" />
										{/if}
										<span>{drv.label}</span>
									</span>
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-900 dark:text-gray-100">
									{fmtInt(row.total_messages)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtInt(row.batches_count)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtInt(row.sent_count)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtInt(row.delivered_count)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtInt(row.failed_count)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-800 dark:text-gray-200">
									{fmtBDT(row.revenue)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtBDT(row.operator_cost)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtBDT(row.dipping_cost)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right font-semibold tabular-nums text-gray-950 dark:text-white">
									{fmtBDT(row.total_expenditure)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums {row.profit < 0 ? 'font-semibold text-rose-600 dark:text-rose-400' : 'text-gray-800 dark:text-gray-200'}">
									{fmtBDT(row.profit)}
								</td>
								{#if visibleCols.provider_balance}
									<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-600 dark:text-gray-400">
										{row.provider_balance ?? '—'}
									</td>
								{/if}
								{#if visibleCols.health_status}
									<td class="whitespace-nowrap px-4 py-3.5">
										<span class="inline-flex rounded-md border px-2 py-0.5 text-[11px] font-semibold {healthClasses(row.health_status)}">
											{row.health_status || 'Unknown'}
										</span>
									</td>
								{/if}
								{#if visibleCols.is_enabled}
									<td class="whitespace-nowrap px-4 py-3.5">
										<span class="inline-flex rounded-md border px-2 py-0.5 text-[11px] font-semibold {row.is_enabled ? 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300' : 'border-gray-200 bg-gray-100 text-gray-600 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-400'}">
											{row.is_enabled ? 'Yes' : 'No'}
										</span>
									</td>
								{/if}
							</tr>
						{/each}
					{/if}
				</tbody>

				<!-- Filament-style Table Summary Row -->
				{#if rows.length > 0}
					<tfoot class="border-t-2 border-gray-200 bg-gray-50/70 text-xs dark:border-gray-700 dark:bg-gray-800/50">
						<tr class="border-b border-gray-200/80 text-[11px] font-semibold text-gray-700 dark:border-gray-700 dark:text-gray-300">
							<td colspan={2} class="px-4 py-2.5 font-bold text-gray-900 dark:text-white">Summary</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Total SMS</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Bulk Batches</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Dispatched</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Delivered</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Failed</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Customer Spend</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Gateway Cost</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Dipping Cost</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Total Expenditure</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Profit / Margin</td>
							{#if extraVisibleColCount > 0}
								<td colspan={extraVisibleColCount}></td>
							{/if}
						</tr>
						<tr class="bg-white dark:bg-gray-900/60">
							<td colspan={2} class="px-4 py-3 font-semibold text-gray-900 dark:text-white">Total</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(summary.total_messages)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(summary.batches_count)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(summary.sent_count)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(summary.delivered_count)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(summary.failed_count)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(summary.total_revenue)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(summary.total_operator_cost)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(summary.total_dipping_cost)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(summary.total_expenditure)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(summary.total_profit)}</div>
							</td>
							{#if extraVisibleColCount > 0}
								<td colspan={extraVisibleColCount}></td>
							{/if}
						</tr>
					</tfoot>
				{/if}
			</table>
		</div>

		<!-- Pagination Footer -->
		<Pagination
			{total}
			page={currentPage}
			{perPage}
			perPageOptions={[10, 25, 50, 100]}
			{loading}
			onPageChange={(page) => void loadReport(page)}
			onPerPageChange={(size) => {
				perPage = size;
				void loadReport(1);
			}}
		/>
	</div>

	<!-- Bottom Card: Provider Summary & Total Calculation (exact match to provider-report.blade.php) -->
	<div class="rounded-xl bg-white p-6 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
		<div class="flex flex-col gap-1 border-b border-gray-100 pb-4 sm:flex-row sm:items-center sm:justify-between dark:border-white/5">
			<div>
				<h3 class="text-base font-semibold text-gray-950 dark:text-white">
					Provider Summary & Total Calculation
				</h3>
				<p class="text-sm text-gray-500 dark:text-gray-400">{timeframeLabel}</p>
			</div>
			<div>
				<span class="inline-flex items-center rounded-md bg-gray-100 px-2.5 py-0.5 text-xs font-medium text-gray-700 dark:bg-white/10 dark:text-gray-300">
					{fmtInt(summary.gateway_count)} Gateways
				</span>
			</div>
		</div>

		<!-- 4 Summary Sub-Cards Grid -->
		<div class="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
			<!-- 1. Total SMS Messages -->
			<div class="rounded-xl bg-gray-50/50 p-5 ring-1 ring-gray-950/5 dark:bg-white/5 dark:ring-white/10">
				<div class="text-sm font-medium text-gray-500 dark:text-gray-400">Total SMS Messages</div>
				<div class="mt-2 text-2xl font-semibold tracking-tight tabular-nums text-gray-950 dark:text-white">
					{fmtInt(summary.total_messages)}
				</div>
				<div class="mt-3 flex items-center justify-between gap-2 border-t border-gray-100 pt-2 text-xs text-gray-500 dark:border-white/5 dark:text-gray-400">
					<span>Bulk Batches: <strong class="font-medium text-gray-700 dark:text-gray-300">{fmtInt(summary.batches_count)}</strong></span>
					<span>Dispatched: <strong class="font-medium text-gray-700 dark:text-gray-300">{fmtInt(summary.sent_count)}</strong></span>
				</div>
			</div>

			<!-- 2. Delivered Messages -->
			<div class="rounded-xl bg-gray-50/50 p-5 ring-1 ring-gray-950/5 dark:bg-white/5 dark:ring-white/10">
				<div class="text-sm font-medium text-gray-500 dark:text-gray-400">Delivered Messages</div>
				<div class="mt-2 flex items-baseline gap-2">
					<span class="text-2xl font-semibold tracking-tight tabular-nums text-gray-950 dark:text-white">
						{fmtInt(summary.delivered_count)}
					</span>
					<span class="text-xs font-medium text-emerald-600 dark:text-emerald-400">
						({summary.delivery_rate}%)
					</span>
				</div>
				<div class="mt-3 flex items-center justify-between gap-2 border-t border-gray-100 pt-2 text-xs text-gray-500 dark:border-white/5 dark:text-gray-400">
					<span>Failed: <strong class="font-medium text-gray-700 dark:text-gray-300">{fmtInt(summary.failed_count)}</strong></span>
					<span>Delivered: <strong class="font-medium text-emerald-600 dark:text-emerald-400">{fmtInt(summary.delivered_count)}</strong></span>
				</div>
			</div>

			<!-- 3. Total Customer Spend -->
			<div class="rounded-xl bg-gray-50/50 p-5 ring-1 ring-gray-950/5 dark:bg-white/5 dark:ring-white/10">
				<div class="text-sm font-medium text-gray-500 dark:text-gray-400">Total Customer Spend</div>
				<div class="mt-2 text-2xl font-semibold tracking-tight tabular-nums text-gray-950 dark:text-white">
					{fmtBDT(summary.total_revenue)}
				</div>
				<div class="mt-3 border-t border-gray-100 pt-2 text-xs text-gray-500 dark:border-white/5 dark:text-gray-400">
					Revenue charged to customers
				</div>
			</div>

			<!-- 4. Total Expenditure -->
			<div class="rounded-xl bg-gray-50/50 p-5 ring-1 ring-gray-950/5 dark:bg-white/5 dark:ring-white/10">
				<div class="text-sm font-medium text-gray-500 dark:text-gray-400">Total Expenditure</div>
				<div class="mt-2 text-2xl font-semibold tracking-tight tabular-nums text-gray-950 dark:text-white">
					{fmtBDT(summary.total_expenditure)}
				</div>
				<div class="mt-3 flex items-center justify-between gap-2 border-t border-gray-100 pt-2 text-xs text-gray-500 dark:border-white/5 dark:text-gray-400">
					<span>Gateway: <strong class="font-medium text-gray-700 dark:text-gray-300">{fmtBDT(summary.total_operator_cost)}</strong></span>
					<span>Dipping: <strong class="font-medium text-gray-700 dark:text-gray-300">{fmtBDT(summary.total_dipping_cost)}</strong></span>
				</div>
			</div>
		</div>

		<!-- Margin Summary Banner -->
		<div class="mt-4 flex flex-col gap-4 rounded-xl bg-gray-50/80 p-4 ring-1 ring-gray-950/5 sm:flex-row sm:items-center sm:justify-between dark:bg-white/5 dark:ring-white/10">
			<div>
				<div class="text-sm font-medium text-gray-950 dark:text-white">
					{summary.total_profit >= 0 ? 'Net Operating Margin' : 'Net Operating Deficit'}
				</div>
				<div class="text-xs text-gray-500 dark:text-gray-400">
					Customer Spend ({fmtBDT(summary.total_revenue)}) - Total Expenditure ({fmtBDT(summary.total_expenditure)})
				</div>
			</div>
			<div class="text-left sm:text-right">
				<div class="text-xl font-semibold tracking-tight tabular-nums {summary.total_profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}">
					{fmtBDT(summary.total_profit)}
				</div>
				<div class="text-xs text-gray-500 dark:text-gray-400">
					Margin: {summary.margin_rate}%
				</div>
			</div>
		</div>
	</div>
</div>
