<script lang="ts">
	import { onMount } from 'svelte';
	import { supermanApi } from '$lib/superman-api.js';
	import Pagination from '$lib/components/common/Pagination.svelte';
	import { exportToExcel, exportToPDF, type ExportColumn } from '$lib/utils/export.js';

	interface CustomerReportRow {
		id: number;
		report_date: string;
		user_id: number;
		business_name: string;
		customer_name: string;
		email: string;
		phone: string;
		balance: number;
		total_sms: number;
		delivered_count: number;
		failed_count: number;
		masking_count: number;
		non_masking_count: number;
		customer_spend: number;
		provider_cost: number;
		profit: number;
		last_sms_sent: string | null;
	}

	interface CustomerReportSummary {
		total_companies: number;
		total_sms: number;
		delivered_count: number;
		failed_count: number;
		masking_count: number;
		non_masking_count: number;
		delivery_rate: number;
		failure_rate: number;
		customer_spend: number;
		provider_cost: number;
		total_profit: number;
		margin_rate: number;
		total_balance: number;
	}

	interface CustomerOpt {
		id: number;
		name: string;
		email: string;
		business_name: string;
	}

	interface IdNameOpt {
		id: number;
		name: string;
	}

	const emptySummary: CustomerReportSummary = {
		total_companies: 0,
		total_sms: 0,
		delivered_count: 0,
		failed_count: 0,
		masking_count: 0,
		non_masking_count: 0,
		delivery_rate: 0,
		failure_rate: 0,
		customer_spend: 0,
		provider_cost: 0,
		total_profit: 0,
		margin_rate: 0,
		total_balance: 0
	};

	const presets = [
		{ key: 'today', label: 'Today' },
		{ key: 'yesterday', label: 'Yesterday' },
		{ key: 'this_week', label: 'This Week' },
		{ key: 'last_week', label: 'Last Week' },
		{ key: 'this_month', label: 'This Month' },
		{ key: 'last_month', label: 'Last Month' },
		{ key: 'this_year', label: 'This Year' },
		{ key: 'all', label: 'All Time' }
	] as const;

	let rows = $state<CustomerReportRow[]>([]);
	let summary = $state<CustomerReportSummary>({ ...emptySummary });
	let companies = $state<string[]>([]);
	let customers = $state<CustomerOpt[]>([]);
	let providers = $state<IdNameOpt[]>([]);
	let senders = $state<IdNameOpt[]>([]);

	let loading = $state(true);
	let error = $state<string | null>(null);
	let exporting = $state<'excel' | 'pdf' | null>(null);

	// Filters (synced top date bar & filter bar, matching Laravel CustomerReportsPage)
	let datePreset = $state<string>('all');
	let fromDate = $state('');
	let toDate = $state('');
	let companyName = $state('');
	let customerId = $state('');
	let smsType = $state('');
	let smsStatus = $state('');
	let gatewayId = $state('');
	let senderId = $state('');
	let groupBy = $state<'daily' | 'customer'>('daily');
	let search = $state('');

	let sortKey = $state('report_date');
	let sortDir = $state<'asc' | 'desc'>('desc');
	let currentPage = $state(1);
	let perPage = $state(25);
	let total = $state(0);

	let requestSeq = 0;
	let searchTimer: ReturnType<typeof setTimeout> | undefined;

	function toISODate(d: Date): string {
		const y = d.getFullYear();
		const m = String(d.getMonth() + 1).padStart(2, '0');
		const day = String(d.getDate()).padStart(2, '0');
		return `${y}-${m}-${day}`;
	}

	function setDatePreset(preset: string) {
		datePreset = preset;
		const now = new Date();
		const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());

		switch (preset) {
			case 'today': {
				const s = toISODate(today);
				fromDate = s;
				toDate = s;
				break;
			}
			case 'yesterday': {
				const y = new Date(today);
				y.setDate(y.getDate() - 1);
				const s = toISODate(y);
				fromDate = s;
				toDate = s;
				break;
			}
			case 'this_week': {
				// Monday to Sunday (matches Carbon startOfWeek / endOfWeek)
				const dow = (today.getDay() + 6) % 7;
				const start = new Date(today);
				start.setDate(today.getDate() - dow);
				const end = new Date(start);
				end.setDate(start.getDate() + 6);
				fromDate = toISODate(start);
				toDate = toISODate(end);
				break;
			}
			case 'last_week': {
				const dow = (today.getDay() + 6) % 7;
				const start = new Date(today);
				start.setDate(today.getDate() - dow - 7);
				const end = new Date(start);
				end.setDate(start.getDate() + 6);
				fromDate = toISODate(start);
				toDate = toISODate(end);
				break;
			}
			case 'this_month': {
				const start = new Date(today.getFullYear(), today.getMonth(), 1);
				const end = new Date(today.getFullYear(), today.getMonth() + 1, 0);
				fromDate = toISODate(start);
				toDate = toISODate(end);
				break;
			}
			case 'last_month': {
				const start = new Date(today.getFullYear(), today.getMonth() - 1, 1);
				const end = new Date(today.getFullYear(), today.getMonth(), 0);
				fromDate = toISODate(start);
				toDate = toISODate(end);
				break;
			}
			case 'this_year': {
				const start = new Date(today.getFullYear(), 0, 1);
				const end = new Date(today.getFullYear(), 11, 31);
				fromDate = toISODate(start);
				toDate = toISODate(end);
				break;
			}
			case 'all':
			default:
				fromDate = '';
				toDate = '';
				break;
		}
		void loadReport(1);
	}

	function handleManualDateChange() {
		datePreset = fromDate || toDate ? 'custom' : 'all';
		void loadReport(1);
	}

	function resetAllFilters() {
		datePreset = 'all';
		fromDate = '';
		toDate = '';
		companyName = '';
		customerId = '';
		smsType = '';
		smsStatus = '';
		gatewayId = '';
		senderId = '';
		groupBy = 'daily';
		search = '';
		void loadReport(1);
	}

	function buildParams(): URLSearchParams {
		const params = new URLSearchParams();
		if (fromDate) params.set('from', fromDate);
		if (toDate) params.set('to', toDate);
		if (companyName) params.set('company_name', companyName);
		if (customerId) params.set('customer_id', customerId);
		if (smsType) params.set('sms_type', smsType);
		if (smsStatus) params.set('sms_status', smsStatus);
		if (gatewayId) params.set('gateway_id', gatewayId);
		if (senderId) params.set('sender_id', senderId);
		params.set('group_by', groupBy);
		if (search.trim()) params.set('search', search.trim());
		params.set('sort', sortKey);
		params.set('dir', sortDir);
		return params;
	}

	async function loadOptions() {
		try {
			const res = await supermanApi.get<{
				data: {
					companies: string[];
					customers: CustomerOpt[];
					providers: IdNameOpt[];
					senders: IdNameOpt[];
				};
			}>('/api/v1/superman/reports/customer/options');
			companies = res.data?.companies ?? [];
			customers = res.data?.customers ?? [];
			providers = res.data?.providers ?? [];
			senders = res.data?.senders ?? [];
		} catch {
			// Dropdown options degrade gracefully.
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
				data: CustomerReportRow[];
				summary?: CustomerReportSummary;
				meta?: { page: number; per_page: number; total: number };
			}>(`/api/v1/superman/reports/customer?${params.toString()}`);

			if (seq !== requestSeq) return;
			rows = res.data ?? [];
			summary = res.summary ?? { ...emptySummary };
			total = res.meta?.total ?? rows.length;
		} catch (err: unknown) {
			if (seq !== requestSeq) return;
			error = err instanceof Error ? err.message : 'Failed to load customer reports.';
			rows = [];
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function debouncedSearch() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => void loadReport(1), 320);
	}

	function toggleSort(key: string) {
		if (sortKey === key) {
			sortDir = sortDir === 'asc' ? 'desc' : 'asc';
		} else {
			sortKey = key;
			sortDir = key === 'business_name' || key === 'customer_name' ? 'asc' : 'desc';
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

	function fmtReportDate(state?: string | null): string {
		if (!state) return '—';
		if (state.includes('~') || state.startsWith('Since') || state.startsWith('Until') || state === 'All Time') {
			return state;
		}
		const d = new Date(`${state}T00:00:00`);
		if (Number.isNaN(d.getTime())) return state;
		return d.toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric' });
	}

	function fmtDateTime(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleDateString('en-GB', {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit',
			hour12: true
		});
	}

	let timeframeLabel = $derived.by(() => {
		if (fromDate && toDate) {
			if (fromDate === toDate) return `Showing data for ${fmtLongDate(fromDate)}`;
			return `Showing data from ${fmtLongDate(fromDate)} to ${fmtLongDate(toDate)}`;
		}
		if (fromDate) return `Showing data since ${fmtLongDate(fromDate)}`;
		if (toDate) return `Showing data up to ${fmtLongDate(toDate)}`;
		return 'Showing all-time cumulative data';
	});

	// Current page summary (matches Filament "This page" summarizer row)
	let pageSummary = $derived.by(() => {
		let totalSms = 0;
		let delivered = 0;
		let failed = 0;
		let masking = 0;
		let nonMasking = 0;
		let spend = 0;
		let providerCost = 0;
		let profit = 0;
		for (const r of rows) {
			totalSms += Number(r.total_sms || 0);
			delivered += Number(r.delivered_count || 0);
			failed += Number(r.failed_count || 0);
			masking += Number(r.masking_count || 0);
			nonMasking += Number(r.non_masking_count || 0);
			spend += Number(r.customer_spend || 0);
			providerCost += Number(r.provider_cost || 0);
			profit += Number(r.profit || 0);
		}
		return { totalSms, delivered, failed, masking, nonMasking, spend, providerCost, profit };
	});

	// Active filter chips (matches Filament active filters bar)
	interface FilterChip {
		key: string;
		label: string;
		clear: () => void;
	}

	let activeChips = $derived.by<FilterChip[]>(() => {
		const chips: FilterChip[] = [];
		if (companyName) {
			chips.push({
				key: 'company',
				label: `Company Name: ${companyName}`,
				clear: () => {
					companyName = '';
					void loadReport(1);
				}
			});
		}
		if (customerId) {
			const c = customers.find((item) => String(item.id) === String(customerId));
			chips.push({
				key: 'customer',
				label: `Customer Name: ${c?.name ?? customerId}`,
				clear: () => {
					customerId = '';
					void loadReport(1);
				}
			});
		}
		if (smsType) {
			chips.push({
				key: 'sms_type',
				label: `SMS Type: ${smsType === 'masking' ? 'Masking' : 'Non-Masking'}`,
				clear: () => {
					smsType = '';
					void loadReport(1);
				}
			});
		}
		if (smsStatus) {
			chips.push({
				key: 'sms_status',
				label: `SMS Status: ${smsStatus.charAt(0).toUpperCase() + smsStatus.slice(1)}`,
				clear: () => {
					smsStatus = '';
					void loadReport(1);
				}
			});
		}
		if (gatewayId) {
			const g = providers.find((item) => String(item.id) === String(gatewayId));
			chips.push({
				key: 'gateway',
				label: `Provider: ${g?.name ?? gatewayId}`,
				clear: () => {
					gatewayId = '';
					void loadReport(1);
				}
			});
		}
		if (senderId) {
			const s = senders.find((item) => String(item.id) === String(senderId));
			chips.push({
				key: 'sender',
				label: `Sender ID: ${s?.name ?? senderId}`,
				clear: () => {
					senderId = '';
					void loadReport(1);
				}
			});
		}
		chips.push({
			key: 'group_by',
			label: `Grouping: ${groupBy === 'customer' ? 'Customer Summary' : 'Daily (Date & Customer)'}`,
			clear: () => {
				groupBy = 'daily';
				void loadReport(1);
			}
		});
		if (fromDate) {
			chips.push({
				key: 'from',
				label: `From Date: ${fmtLongDate(fromDate)}`,
				clear: () => {
					fromDate = '';
					datePreset = toDate ? 'custom' : 'all';
					void loadReport(1);
				}
			});
		}
		if (toDate) {
			chips.push({
				key: 'to',
				label: `To Date: ${fmtLongDate(toDate)}`,
				clear: () => {
					toDate = '';
					datePreset = fromDate ? 'custom' : 'all';
					void loadReport(1);
				}
			});
		}
		return chips;
	});

	interface ExportRow {
		report_date: string;
		business_name: string;
		customer_label: string;
		total_sms: number;
		delivered_count: number;
		failed_count: number;
		masking_count: number;
		non_masking_count: number;
		customer_spend: string;
		provider_cost: string;
		profit: string;
		balance: string;
		last_sms_sent: string;
	}

	const exportColumns: ExportColumn<ExportRow>[] = [
		{ header: 'Date', key: 'report_date' },
		{ header: 'Company Name', key: 'business_name' },
		{ header: 'Customer Name', key: 'customer_label' },
		{ header: 'Total SMS', key: 'total_sms' },
		{ header: 'Delivered', key: 'delivered_count' },
		{ header: 'Failed', key: 'failed_count' },
		{ header: 'Masking SMS', key: 'masking_count' },
		{ header: 'Non-Masking SMS', key: 'non_masking_count' },
		{ header: 'Customer Spend (BDT)', key: 'customer_spend' },
		{ header: 'Provider Cost (BDT)', key: 'provider_cost' },
		{ header: 'Profit (BDT)', key: 'profit' },
		{ header: 'Balance (BDT)', key: 'balance' },
		{ header: 'Last SMS Sent', key: 'last_sms_sent' }
	];

	async function runExport(kind: 'excel' | 'pdf') {
		if (exporting) return;
		exporting = kind;
		error = null;
		try {
			const params = buildParams();
			params.set('export', '1');
			const res = await supermanApi.get<{
				data: CustomerReportRow[];
				summary?: CustomerReportSummary;
			}>(`/api/v1/superman/reports/customer?${params.toString()}`);

			const data = res.data ?? [];
			const sum = res.summary ?? summary;
			if (data.length === 0) {
				error = 'No records available to export.';
				return;
			}

			const exportRows: ExportRow[] = data.map((r) => ({
				report_date: fmtReportDate(r.report_date),
				business_name: r.business_name || '—',
				customer_label: r.customer_name + (r.email ? ` (${r.email})` : ''),
				total_sms: r.total_sms,
				delivered_count: r.delivered_count,
				failed_count: r.failed_count,
				masking_count: r.masking_count,
				non_masking_count: r.non_masking_count,
				customer_spend: Number(r.customer_spend || 0).toFixed(2),
				provider_cost: Number(r.provider_cost || 0).toFixed(2),
				profit: Number(r.profit || 0).toFixed(2),
				balance: Number(r.balance || 0).toFixed(2),
				last_sms_sent: fmtDateTime(r.last_sms_sent)
			}));

			exportRows.push({
				report_date: 'TOTAL',
				business_name: `${sum.total_companies} Companies`,
				customer_label: '—',
				total_sms: sum.total_sms,
				delivered_count: sum.delivered_count,
				failed_count: sum.failed_count,
				masking_count: sum.masking_count,
				non_masking_count: sum.non_masking_count,
				customer_spend: Number(sum.customer_spend || 0).toFixed(2),
				provider_cost: Number(sum.provider_cost || 0).toFixed(2),
				profit: Number(sum.total_profit || 0).toFixed(2),
				balance: Number(sum.total_balance || 0).toFixed(2),
				last_sms_sent: '—'
			});

			const opts = {
				title: 'Customer Reports',
				filterSummary: timeframeLabel,
				summary: [
					{ label: 'Companies', value: fmtInt(sum.total_companies) },
					{ label: 'Total SMS', value: fmtInt(sum.total_sms) },
					{ label: 'Delivered', value: `${fmtInt(sum.delivered_count)} (${sum.delivery_rate}%)` },
					{ label: 'Customer Spend', value: fmtBDT(sum.customer_spend) },
					{ label: 'Provider Cost', value: fmtBDT(sum.provider_cost) },
					{ label: 'Total Profit', value: `${fmtBDT(sum.total_profit)} (${sum.margin_rate}%)` }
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

	onMount(() => {
		void loadOptions();
		void loadReport(1);
		return () => {
			clearTimeout(searchTimer);
		};
	});
</script>

<svelte:head>
	<title>Customer Reports — Superman Administrator</title>
</svelte:head>

<div class="space-y-4">
	<!-- Page Header -->
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<h1 class="text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Customer Reports</h1>
		<div class="flex flex-wrap items-center gap-2">
			<button
				type="button"
				onclick={resetAllFilters}
				class="inline-flex items-center gap-1.5 rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs font-semibold text-gray-700 shadow-xs transition hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:hover:bg-gray-800"
			>
				<svg class="h-4 w-4 text-gray-500" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0 3.181 3.183a8.25 8.25 0 0 0 13.803-3.7M4.031 9.865a8.25 8.25 0 0 1 13.803-3.7l3.181 3.182m0-4.991v4.99" />
				</svg>
				Reset Filters
			</button>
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

	<!-- Date Selector & Controls Card -->
	<div class="rounded-2xl bg-white p-5 shadow-xs ring-1 ring-gray-950/5 transition-all dark:bg-gray-900 dark:ring-white/10">
		<div class="flex flex-col gap-4 border-b border-gray-100 pb-4 lg:flex-row lg:items-center lg:justify-between dark:border-white/5">
			<div class="space-y-1">
				<div class="flex flex-wrap items-center gap-3">
					<h2 class="text-base sm:text-lg font-bold tracking-tight text-gray-950 dark:text-white">
						Customer SMS Usage & Performance Report
					</h2>
					<span class="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-3 py-1 text-xs font-semibold text-emerald-700 ring-1 ring-inset ring-emerald-600/20 dark:bg-emerald-950/60 dark:text-emerald-300">
						<span class="h-1.5 w-1.5 animate-pulse rounded-full bg-emerald-600 dark:bg-emerald-400"></span>
						Total SMS: {fmtInt(summary.total_sms)}
					</span>
				</div>
				<p class="text-xs text-gray-500 dark:text-gray-400">{timeframeLabel}</p>
			</div>

			<!-- Date Range Controls & Reset -->
			<div class="flex flex-wrap items-center gap-2">
				<div class="flex flex-wrap items-center gap-2 rounded-xl bg-gray-50/80 p-1.5 ring-1 ring-gray-950/5 dark:bg-white/5 dark:ring-white/10">
					<div class="flex items-center gap-1.5">
						<label for="cust-top-from" class="pl-1 text-[11px] font-medium text-gray-500 dark:text-gray-400">From:</label>
						<input
							id="cust-top-from"
							type="date"
							bind:value={fromDate}
							onchange={handleManualDateChange}
							class="block w-34 rounded-lg border-0 bg-white px-2 py-1 text-xs text-gray-900 ring-1 ring-inset ring-gray-200 focus:ring-2 focus:ring-emerald-600 dark:bg-gray-800 dark:text-white dark:ring-white/10"
						/>
					</div>
					<div class="flex items-center gap-1.5">
						<label for="cust-top-to" class="text-[11px] font-medium text-gray-500 dark:text-gray-400">To:</label>
						<input
							id="cust-top-to"
							type="date"
							bind:value={toDate}
							onchange={handleManualDateChange}
							class="block w-34 rounded-lg border-0 bg-white px-2 py-1 text-xs text-gray-900 ring-1 ring-inset ring-gray-200 focus:ring-2 focus:ring-emerald-600 dark:bg-gray-800 dark:text-white dark:ring-white/10"
						/>
					</div>
				</div>

				<button
					type="button"
					onclick={resetAllFilters}
					class="inline-flex items-center gap-1.5 rounded-xl bg-rose-50 px-3 py-1.5 text-xs font-semibold text-rose-700 shadow-xs ring-1 ring-inset ring-rose-600/25 transition-colors hover:bg-rose-100 dark:bg-rose-950/40 dark:text-rose-300 dark:hover:bg-rose-900/50"
					title="Reset all filters and date selection"
				>
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0 3.181 3.183a8.25 8.25 0 0 0 13.803-3.7M4.031 9.865a8.25 8.25 0 0 1 13.803-3.7l3.181 3.182m0-4.991v4.99" />
					</svg>
					Reset Filters
				</button>
			</div>
		</div>

		<!-- Date Presets Pill Bar -->
		<div class="mt-3.5 flex flex-wrap items-center gap-1.5 sm:gap-2">
			<span class="mr-1 flex items-center gap-1 text-xs font-semibold text-gray-500 dark:text-gray-400">
				<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="M6.75 3v2.25M17.25 3v2.25M3 18.75V7.5a2.25 2.25 0 0 1 2.25-2.25h13.5A2.25 2.25 0 0 1 21 7.5v11.25m-18 0A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75m-18 0v-7.5A2.25 2.25 0 0 1 5.25 9h13.5A2.25 2.25 0 0 1 21 11.25v7.5" />
				</svg>
				Presets:
			</span>
			{#each presets as preset}
				<button
					type="button"
					onclick={() => setDatePreset(preset.key)}
					class="rounded-lg px-3 py-1 text-xs font-semibold shadow-2xs transition-all {datePreset === preset.key
						? 'bg-emerald-600 text-white ring-1 ring-emerald-500 shadow-emerald-500/20'
						: 'bg-gray-100/80 text-gray-700 ring-1 ring-inset ring-gray-950/5 hover:bg-gray-200/80 dark:bg-white/5 dark:text-gray-300 dark:ring-white/10 dark:hover:bg-white/10'}"
				>
					{preset.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- 8 Dynamic Summary Cards Grid -->
	<div class="grid grid-cols-2 gap-2.5 sm:grid-cols-4 xl:grid-cols-8">
		<!-- 1. Companies -->
		<div class="flex flex-col justify-between rounded-xl bg-white p-3.5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between gap-1">
				<span class="text-[10px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">Companies</span>
				<span class="shrink-0 rounded-md bg-purple-50 p-1 text-purple-600 dark:bg-purple-950/50 dark:text-purple-400">
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M3.75 21h16.5M4.5 3h15M5.25 3v18m13.5-18v18M9 6.75h1.5m-1.5 3h1.5m-1.5 3h1.5m3-6H15m-1.5 3H15m-1.5 3H15M9 21v-3.375c0-.621.504-1.125 1.125-1.125h3.75c.621 0 1.125.504 1.125 1.125V21" />
					</svg>
				</span>
			</div>
			<div class="mt-2">
				<div class="text-lg font-bold tracking-tight tabular-nums text-gray-950 dark:text-white">
					{fmtInt(summary.total_companies)}
				</div>
				<div class="mt-0.5 text-[11px] text-gray-500 dark:text-gray-400">Active clients</div>
			</div>
		</div>

		<!-- 2. Total SMS -->
		<div class="flex flex-col justify-between rounded-xl bg-white p-3.5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between gap-1">
				<span class="text-[10px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">Total SMS</span>
				<span class="shrink-0 rounded-md bg-blue-50 p-1 text-blue-600 dark:bg-blue-950/50 dark:text-blue-400">
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M7.5 8.25h9m-9 3H12m-9.75 1.51c0 1.6 1.123 2.994 2.707 3.227 1.129.166 2.27.293 3.423.379.35.026.67.21.865.501L12 21l2.755-4.133a1.14 1.14 0 0 1 .865-.501 48.172 48.172 0 0 0 3.423-.379c1.584-.233 2.707-1.626 2.707-3.228V6.741c0-1.602-1.123-2.995-2.707-3.228A48.394 48.394 0 0 0 12 3c-2.392 0-4.744.175-7.043.513C3.373 3.746 2.25 5.14 2.25 6.741v6.018z" />
					</svg>
				</span>
			</div>
			<div class="mt-2">
				<div class="text-lg font-bold tracking-tight tabular-nums text-gray-950 dark:text-white">
					{fmtInt(summary.total_sms)}
				</div>
				<div
					class="mt-0.5 truncate text-[10px] text-gray-500 dark:text-gray-400"
					title={`Masking: ${fmtInt(summary.masking_count)} | Non-Masking: ${fmtInt(summary.non_masking_count)}`}
				>
					M: {fmtInt(summary.masking_count)} · NM: {fmtInt(summary.non_masking_count)}
				</div>
			</div>
		</div>

		<!-- 3. Delivered -->
		<div class="flex flex-col justify-between rounded-xl bg-white p-3.5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between gap-1">
				<span class="text-[10px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">Delivered</span>
				<span class="shrink-0 rounded-md bg-emerald-50 p-1 text-emerald-600 dark:bg-emerald-950/50 dark:text-emerald-400">
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
					</svg>
				</span>
			</div>
			<div class="mt-2">
				<div class="text-lg font-bold tracking-tight tabular-nums text-emerald-600 dark:text-emerald-400">
					{fmtInt(summary.delivered_count)}
				</div>
				<div class="mt-0.5 text-[11px] font-medium text-emerald-600 dark:text-emerald-400">
					{summary.delivery_rate}% Delivery
				</div>
			</div>
		</div>

		<!-- 4. Failed -->
		<div class="flex flex-col justify-between rounded-xl bg-white p-3.5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between gap-1">
				<span class="text-[10px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400">Failed</span>
				<span class="shrink-0 rounded-md bg-rose-50 p-1 text-rose-600 dark:bg-rose-950/50 dark:text-rose-400">
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="m9.75 9.75 4.5 4.5m0-4.5-4.5 4.5M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
					</svg>
				</span>
			</div>
			<div class="mt-2">
				<div class="text-lg font-bold tracking-tight tabular-nums {summary.failed_count > 0 ? 'text-rose-600 dark:text-rose-400' : 'text-gray-950 dark:text-white'}">
					{fmtInt(summary.failed_count)}
				</div>
				<div class="mt-0.5 text-[11px] font-medium {summary.failed_count > 0 ? 'text-rose-600 dark:text-rose-400' : 'text-gray-500 dark:text-gray-400'}">
					{summary.failure_rate}% Failure
				</div>
			</div>
		</div>

		<!-- 5. Customer Spend -->
		<div class="flex flex-col justify-between rounded-xl bg-white p-3.5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between gap-1">
				<span class="text-[10px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400 leading-tight">Customer Spend</span>
				<span class="shrink-0 rounded-md bg-amber-50 p-1 text-amber-600 dark:bg-amber-950/50 dark:text-amber-400">
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M2.25 18.75a60.07 60.07 0 0 1 15.797 2.101c.727.198 1.453-.342 1.453-1.096V18.75M3.75 4.5v.75A.75.75 0 0 1 3 6H2.25m0 0v8.25m0 0a60.114 60.114 0 0 0 15.797 2.101c.727.198 1.453-.342 1.453-1.096V6H20.25a.75.75 0 0 1-.75-.75V4.5m0 0A.75.75 0 0 0 18.75 3.75h-13.5A.75.75 0 0 0 4.5 4.5m15 0H4.5" />
					</svg>
				</span>
			</div>
			<div class="mt-2">
				<div class="text-sm 2xl:text-base font-bold tracking-tight tabular-nums text-gray-950 dark:text-white break-words" title={fmtBDT(summary.customer_spend)}>
					{fmtBDT(summary.customer_spend)}
				</div>
				<div class="mt-0.5 text-[11px] text-gray-500 dark:text-gray-400">Billed revenue</div>
			</div>
		</div>

		<!-- 6. Provider Cost -->
		<div class="flex flex-col justify-between rounded-xl bg-white p-3.5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between gap-1">
				<span class="text-[10px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400 leading-tight">Provider Cost</span>
				<span class="shrink-0 rounded-md bg-slate-100 p-1 text-slate-700 dark:bg-white/10 dark:text-slate-300">
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M5.25 14.25h13.5m-13.5 0a3 3 0 0 1-3-3m3 3a3 3 0 1 0 0 6h13.5a3 3 0 1 0 0-6m-16.5-3a3 3 0 0 1 3-3h13.5a3 3 0 0 1 3 3m-19.5 0a4.5 4.5 0 0 1 .9-2.7L5.75 5.1a2.25 2.25 0 0 1 1.8-1.1h8.9a2.25 2.25 0 0 1 1.8 1.1l2.1 3.45a4.5 4.5 0 0 1 .9 2.7" />
					</svg>
				</span>
			</div>
			<div class="mt-2">
				<div class="text-sm 2xl:text-base font-bold tracking-tight tabular-nums text-gray-950 dark:text-white break-words" title={fmtBDT(summary.provider_cost)}>
					{fmtBDT(summary.provider_cost)}
				</div>
				<div class="mt-0.5 text-[11px] text-gray-500 dark:text-gray-400">Gateway & dipping</div>
			</div>
		</div>

		<!-- 7. Total Profit -->
		<div class="flex flex-col justify-between rounded-xl bg-white p-3.5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between gap-1">
				<span class="text-[10px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400 leading-tight">Total Profit</span>
				<span class="shrink-0 rounded-md p-1 {summary.total_profit >= 0 ? 'bg-emerald-50 text-emerald-600 dark:bg-emerald-950/50 dark:text-emerald-400' : 'bg-rose-50 text-rose-600 dark:bg-rose-950/50 dark:text-rose-400'}">
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M2.25 18 9 11.25l4.306 4.307a11.95 11.95 0 0 1 5.814-5.519l2.74-1.22m0 0-5.94-2.28m5.94 2.28-2.28 5.941" />
					</svg>
				</span>
			</div>
			<div class="mt-2">
				<div class="text-sm 2xl:text-base font-bold tracking-tight tabular-nums break-words {summary.total_profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}" title={fmtBDT(summary.total_profit)}>
					{fmtBDT(summary.total_profit)}
				</div>
				<div class="mt-0.5 text-[11px] font-medium {summary.total_profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}">
					Margin: {summary.margin_rate}%
				</div>
			</div>
		</div>

		<!-- 8. Total Balance -->
		<div class="flex flex-col justify-between rounded-xl bg-white p-3.5 shadow-xs ring-1 ring-gray-950/5 dark:bg-gray-900 dark:ring-white/10">
			<div class="flex items-center justify-between gap-1">
				<span class="text-[10px] font-semibold uppercase tracking-wide text-gray-500 dark:text-gray-400 leading-tight">Total Balance</span>
				<span class="shrink-0 rounded-md bg-cyan-50 p-1 text-cyan-600 dark:bg-cyan-950/50 dark:text-cyan-400">
					<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" d="M21 12a2.25 2.25 0 0 0-2.25-2.25H15a3 3 0 1 1-6 0H5.25A2.25 2.25 0 0 0 3 12m18 0v6a2.25 2.25 0 0 1-2.25 2.25H5.25A2.25 2.25 0 0 1 3 18v-6m18 0V9M3 12V9m18 0a2.25 2.25 0 0 0-2.25-2.25H5.25A2.25 2.25 0 0 0 3 9m18 0V6a2.25 2.25 0 0 0-2.25-2.25H5.25A2.25 2.25 0 0 0 3 6v3" />
					</svg>
				</span>
			</div>
			<div class="mt-2">
				<div class="text-sm 2xl:text-base font-bold tracking-tight tabular-nums text-gray-950 dark:text-white break-words" title={fmtBDT(summary.total_balance)}>
					{fmtBDT(summary.total_balance)}
				</div>
				<div class="mt-0.5 text-[11px] text-gray-500 dark:text-gray-400">Customer wallets</div>
			</div>
		</div>
	</div>

	<!-- Profit & Performance Highlight Banner -->
	<div class="flex flex-col gap-3 rounded-xl bg-white/80 p-3.5 ring-1 ring-gray-950/5 backdrop-blur-xs sm:flex-row sm:items-center sm:justify-between dark:bg-gray-900/80 dark:ring-white/10">
		<div class="flex items-center gap-2.5">
			<span class="inline-flex shrink-0 rounded-lg bg-gray-100 p-1.5 text-gray-700 dark:bg-white/10 dark:text-gray-300">
				<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="M12 6v12m-3-2.818.879.659c1.171.879 3.07.879 4.242 0 1.172-.879 1.172-2.303 0-3.182C13.536 12.219 12.768 12 12 12c-.725 0-1.45-.22-2.003-.659-1.106-.879-1.106-2.303 0-3.182s2.9-.879 4.006 0l.415.33M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
				</svg>
			</span>
			<div>
				<span class="text-xs font-semibold text-gray-950 dark:text-white">
					Profit Formula: Profit = Customer Spend − Provider Cost
				</span>
				<span class="block text-xs text-gray-500 sm:ml-2 sm:inline dark:text-gray-400">
					({fmtBDT(summary.customer_spend)} − {fmtBDT(summary.provider_cost)} =
					<strong class={summary.total_profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}>
						{fmtBDT(summary.total_profit)}
					</strong>)
				</span>
			</div>
		</div>
		<div class="flex flex-wrap items-center gap-3 text-xs">
			<span class="inline-flex items-center gap-1 font-medium text-gray-600 dark:text-gray-300">
				Delivery Success: <strong class="text-emerald-600 dark:text-emerald-400">{summary.delivery_rate}%</strong>
			</span>
			<span class="inline-flex items-center gap-1 font-medium text-gray-600 dark:text-gray-300">
				Operating Margin: <strong class={summary.total_profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}>{summary.margin_rate}%</strong>
			</span>
		</div>
	</div>

	<!-- Main Table Card (with Above-Content Filters, Search, Active Filter Chips, Summary Rows & Pagination) -->
	<div class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-xs dark:border-gray-800 dark:bg-gray-900">
		<!-- Above-Content Filters Section -->
		<div class="border-b border-gray-100 p-4 dark:border-gray-800">
			<div class="mb-3 flex items-center justify-between">
				<h3 class="text-sm font-semibold text-gray-900 dark:text-white">Filters</h3>
				<button
					type="button"
					onclick={resetAllFilters}
					class="text-xs font-semibold text-rose-600 hover:text-rose-700 hover:underline dark:text-rose-400"
				>
					Reset
				</button>
			</div>

			<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-7">
				<div>
					<label for="f-company" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">Company Name</label>
					<select
						id="f-company"
						bind:value={companyName}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-2 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					>
						<option value="">All Companies</option>
						{#each companies as bn}
							<option value={bn}>{bn}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="f-customer" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">Customer Name</label>
					<select
						id="f-customer"
						bind:value={customerId}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-2 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					>
						<option value="">All Customers</option>
						{#each customers as c}
							<option value={String(c.id)}>{c.name}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="f-smstype" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">SMS Type</label>
					<select
						id="f-smstype"
						bind:value={smsType}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-2 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					>
						<option value="">All Types</option>
						<option value="masking">Masking</option>
						<option value="non_masking">Non-Masking</option>
					</select>
				</div>

				<div>
					<label for="f-status" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">SMS Status</label>
					<select
						id="f-status"
						bind:value={smsStatus}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-2 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					>
						<option value="">All Statuses</option>
						<option value="delivered">Delivered</option>
						<option value="failed">Failed</option>
						<option value="pending">Pending</option>
					</select>
				</div>

				<div>
					<label for="f-provider" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">Provider</label>
					<select
						id="f-provider"
						bind:value={gatewayId}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-2 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					>
						<option value="">All Providers</option>
						{#each providers as p}
							<option value={String(p.id)}>{p.name}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="f-sender" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">Sender ID</label>
					<select
						id="f-sender"
						bind:value={senderId}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-2 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					>
						<option value="">All Sender IDs</option>
						{#each senders as s}
							<option value={String(s.id)}>{s.name}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="f-grouping" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">Grouping</label>
					<select
						id="f-grouping"
						bind:value={groupBy}
						onchange={() => void loadReport(1)}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-2 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					>
						<option value="daily">Daily (Date & Customer)</option>
						<option value="customer">Customer Summary</option>
					</select>
				</div>

				<div>
					<label for="f-from-date" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">From Date</label>
					<input
						id="f-from-date"
						type="date"
						bind:value={fromDate}
						onchange={handleManualDateChange}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-1.5 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					/>
				</div>

				<div>
					<label for="f-to-date" class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">To Date</label>
					<input
						id="f-to-date"
						type="date"
						bind:value={toDate}
						onchange={handleManualDateChange}
						class="w-full rounded-lg border border-gray-200 bg-white px-2.5 py-1.5 text-xs text-gray-800 outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
					/>
				</div>
			</div>
		</div>

		<!-- Search Row -->
		<div class="flex items-center justify-end border-b border-gray-100 px-4 py-3 dark:border-gray-800">
			<div class="relative w-full sm:w-64">
				<svg class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="m21 21-4.35-4.35M17 10.5a6.5 6.5 0 1 1-13 0 6.5 6.5 0 0 1 13 0Z" />
				</svg>
				<input
					type="search"
					bind:value={search}
					oninput={debouncedSearch}
					placeholder="Search"
					aria-label="Search customer report"
					class="w-full rounded-lg border border-gray-200 bg-white py-1.5 pl-9 pr-3 text-xs text-gray-800 outline-none placeholder:text-gray-400 focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
				/>
			</div>
		</div>

		<!-- Active Filters Pill Bar -->
		<div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-100 bg-gray-50/50 px-4 py-2 dark:border-gray-800 dark:bg-gray-800/30">
			<div class="flex flex-wrap items-center gap-2">
				<span class="text-xs font-medium text-gray-600 dark:text-gray-400">Active filters</span>
				{#each activeChips as chip (chip.key)}
					<span class="inline-flex items-center gap-1 rounded-md border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300">
						<span>{chip.label}</span>
						<button
							type="button"
							onclick={chip.clear}
							class="ml-0.5 text-emerald-600 hover:text-emerald-900 dark:text-emerald-400"
							aria-label={`Remove ${chip.label}`}
						>
							×
						</button>
					</span>
				{/each}
			</div>
			<button
				type="button"
				onclick={resetAllFilters}
				class="rounded p-1 text-gray-400 hover:bg-gray-200/60 hover:text-gray-700 dark:hover:bg-gray-700 dark:hover:text-gray-200"
				title="Clear all filters"
				aria-label="Clear all filters"
			>
				<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" />
				</svg>
			</button>
		</div>

		{#if error}
			<div class="border-b border-rose-100 bg-rose-50 px-4 py-2.5 text-xs text-rose-700 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-300">
				{error}
			</div>
		{/if}

		<!-- Table -->
		<div class="overflow-x-auto">
			<table class="w-full text-left text-[13px] text-gray-700 dark:text-gray-300">
				<thead>
					<tr class="border-b border-gray-200 bg-gray-50/70 text-[10px] font-bold uppercase tracking-wider text-gray-500 dark:border-gray-800 dark:bg-gray-800/50 dark:text-gray-400">
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3" onclick={() => toggleSort('report_date')}>
							Date <span class="ml-0.5 text-gray-400">{sortKey === 'report_date' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3" onclick={() => toggleSort('business_name')}>
							Company Name <span class="ml-0.5 text-gray-400">{sortKey === 'business_name' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3" onclick={() => toggleSort('customer_name')}>
							Customer Name <span class="ml-0.5 text-gray-400">{sortKey === 'customer_name' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('total_sms')}>
							Total SMS <span class="ml-0.5 text-gray-400">{sortKey === 'total_sms' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('delivered_count')}>
							Delivered <span class="ml-0.5 text-gray-400">{sortKey === 'delivered_count' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('failed_count')}>
							Failed <span class="ml-0.5 text-gray-400">{sortKey === 'failed_count' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('masking_count')}>
							Masking SMS <span class="ml-0.5 text-gray-400">{sortKey === 'masking_count' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('non_masking_count')}>
							Non-Masking SMS <span class="ml-0.5 text-gray-400">{sortKey === 'non_masking_count' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('customer_spend')}>
							Customer Spend <span class="ml-0.5 text-gray-400">{sortKey === 'customer_spend' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('provider_cost')}>
							Provider Cost <span class="ml-0.5 text-gray-400">{sortKey === 'provider_cost' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('profit')}>
							Profit <span class="ml-0.5 text-gray-400">{sortKey === 'profit' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('balance')}>
							Balance <span class="ml-0.5 text-gray-400">{sortKey === 'balance' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none whitespace-nowrap px-4 py-3 text-right" onclick={() => toggleSort('last_sms_sent')}>
							Last SMS Sent <span class="ml-0.5 text-gray-400">{sortKey === 'last_sms_sent' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
					</tr>
				</thead>

				<tbody class="divide-y divide-gray-100 dark:divide-gray-800 {loading ? 'opacity-60' : ''}">
					{#if loading && rows.length === 0}
						<tr>
							<td colspan={13} class="px-4 py-16 text-center text-xs text-gray-500">Loading customer reports…</td>
						</tr>
					{:else if rows.length === 0}
						<tr>
							<td colspan={13} class="px-4 py-16 text-center text-xs text-gray-500">No customer SMS usage records found for the selected filters.</td>
						</tr>
					{:else}
						{#each rows as row, idx (`${row.report_date}-${row.user_id}-${idx}`)}
							<tr class="transition-colors hover:bg-gray-50/70 dark:hover:bg-gray-800/30 {idx % 2 === 1 ? 'bg-gray-50/35 dark:bg-gray-800/15' : ''}">
								<td class="whitespace-nowrap px-4 py-3.5 text-gray-700 dark:text-gray-300">
									{fmtReportDate(row.report_date)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 font-bold text-emerald-700 dark:text-emerald-400">
									{row.business_name || '—'}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5">
									<div class="font-medium text-gray-900 dark:text-white">{row.customer_name || '—'}</div>
									{#if row.email}
										<div class="text-[11px] text-gray-500 dark:text-gray-400">{row.email}</div>
									{/if}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right font-semibold tabular-nums text-gray-950 dark:text-white">
									{fmtInt(row.total_sms)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right font-medium tabular-nums text-emerald-600 dark:text-emerald-400">
									{fmtInt(row.delivered_count)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums {row.failed_count > 0 ? 'font-medium text-rose-600 dark:text-rose-400' : 'text-gray-700 dark:text-gray-300'}">
									{fmtInt(row.failed_count)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtInt(row.masking_count)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtInt(row.non_masking_count)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right font-medium tabular-nums text-gray-900 dark:text-gray-100">
									{fmtBDT(row.customer_spend)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtBDT(row.provider_cost)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right font-bold tabular-nums {row.profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}">
									{fmtBDT(row.profit)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{fmtBDT(row.balance)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right text-xs text-gray-500 dark:text-gray-400">
									{fmtDateTime(row.last_sms_sent)}
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>

				<!-- Filament-style Summary Rows ("This page" and "All messages") -->
				{#if rows.length > 0}
					<tfoot class="border-t-2 border-gray-200 bg-gray-50/70 text-xs dark:border-gray-700 dark:bg-gray-800/50">
						<tr class="border-b border-gray-200/80 text-[11px] font-semibold text-gray-700 dark:border-gray-700 dark:text-gray-300">
							<td colspan={3} class="px-4 py-2.5 font-bold text-gray-900 dark:text-white">Summary</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Total SMS</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Delivered</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Failed</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Masking SMS</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Non-Masking SMS</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Customer Spend</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Provider Cost</td>
							<td class="whitespace-nowrap px-4 py-2.5 text-right">Profit</td>
							<td colspan={2}></td>
						</tr>
						<tr class="border-b border-gray-100 bg-white dark:border-gray-800 dark:bg-gray-900/60">
							<td colspan={3} class="px-4 py-3 font-semibold text-gray-900 dark:text-white">This page</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(pageSummary.totalSms)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(pageSummary.delivered)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(pageSummary.failed)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(pageSummary.masking)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(pageSummary.nonMasking)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(pageSummary.spend)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(pageSummary.providerCost)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(pageSummary.profit)}</div>
							</td>
							<td colspan={2}></td>
						</tr>
						<tr class="bg-gray-50/70 dark:bg-gray-800/40">
							<td colspan={3} class="px-4 py-3 font-semibold text-gray-900 dark:text-white">All messages</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(summary.total_sms)}</div>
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
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(summary.masking_count)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtInt(summary.non_masking_count)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(summary.customer_spend)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(summary.provider_cost)}</div>
							</td>
							<td class="whitespace-nowrap px-4 py-3 text-right tabular-nums">
								<div class="text-[11px] font-semibold text-gray-800 dark:text-gray-200">Total</div>
								<div class="text-gray-500 dark:text-gray-400">{fmtBDT(summary.total_profit)}</div>
							</td>
							<td colspan={2}></td>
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
</div>
