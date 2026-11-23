<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';
	import ExportDropdown from '$lib/components/common/ExportDropdown.svelte';
	import Pagination from '$lib/components/common/Pagination.svelte';
	import type { ExportColumn } from '$lib/utils/export.js';

	interface OperatorItem {
		id: number;
		country_id: number;
		country_name: string;
		name: string;
		codes: string[];
		codes_text: string;
		masking_price: number | null;
		non_masking_price: number | null;
		is_active: boolean;
		created_at: string;
		updated_at: string;
	}

	interface CountryOpt {
		id: number;
		name: string;
	}

	let operators = $state<OperatorItem[]>([]);
	let countries = $state<CountryOpt[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let flash = $state<{ type: 'success' | 'error'; text: string } | null>(null);
	let flashTimer: ReturnType<typeof setTimeout> | undefined;

	let search = $state('');
	let countryFilter = $state('');
	let activeFilter = $state<'all' | '1' | '0'>('all');
	let sortKey = $state('name');
	let sortDir = $state<'asc' | 'desc'>('asc');
	let currentPage = $state(1);
	let perPage = $state(10);
	let total = $state(0);

	let showFilters = $state(false);
	let selected = $state<number[]>([]);

	let activeFilterCount = $derived((countryFilter !== '' ? 1 : 0) + (activeFilter !== 'all' ? 1 : 0));
	let allOnPageSelected = $derived(
		operators.length > 0 && operators.every((o) => selected.includes(o.id))
	);

	let requestSeq = 0;
	let searchTimer: ReturnType<typeof setTimeout> | undefined;

	function notify(type: 'success' | 'error', text: string) {
		flash = { type, text };
		clearTimeout(flashTimer);
		flashTimer = setTimeout(() => (flash = null), 5000);
	}

	function buildQuery(): URLSearchParams {
		const q = new URLSearchParams();
		if (search.trim()) q.set('search', search.trim());
		if (countryFilter) q.set('country_id', countryFilter);
		if (activeFilter !== 'all') q.set('is_active', activeFilter);
		q.set('sort', sortKey);
		q.set('dir', sortDir);
		return q;
	}

	async function loadCountries() {
		try {
			const res = await supermanApi.get<{ data: CountryOpt[] }>('/api/v1/superman/countries?per_page=500');
			countries = res.data ?? [];
		} catch {
			// ignore
		}
	}

	async function loadOperators(targetPage = currentPage) {
		const seq = ++requestSeq;
		currentPage = targetPage;
		loading = true;
		error = null;
		try {
			const q = buildQuery();
			q.set('page', String(targetPage));
			q.set('per_page', String(perPage));
			const res = await supermanApi.get<{
				data: OperatorItem[];
				meta?: { page: number; per_page: number; total: number };
			}>(`/api/v1/superman/operators?${q.toString()}`);
			if (seq !== requestSeq) return;
			operators = res.data ?? [];
			total = res.meta?.total ?? operators.length;
		} catch (err: unknown) {
			if (seq !== requestSeq) return;
			error = err instanceof Error ? err.message : 'Failed to load operators.';
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function debouncedSearch() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => void loadOperators(1), 300);
	}

	function toggleSort(key: string) {
		if (sortKey === key) {
			sortDir = sortDir === 'asc' ? 'desc' : 'asc';
		} else {
			sortKey = key;
			sortDir = 'asc';
		}
		void loadOperators(1);
	}

	function toggleSelectAll() {
		if (allOnPageSelected) {
			selected = selected.filter((id) => !operators.some((o) => o.id === id));
		} else {
			selected = [...new Set([...selected, ...operators.map((o) => o.id)])];
		}
	}

	function toggleSelected(id: number) {
		selected = selected.includes(id) ? selected.filter((v) => v !== id) : [...selected, id];
	}

	function handleRowClick(o: OperatorItem, e: MouseEvent) {
		const target = e.target as HTMLElement;
		if (target.closest('a, button, input, .no-row-nav')) return;
		void goto(`/superman/operators/${o.id}`);
	}

	async function bulkDelete() {
		if (selected.length === 0) return;
		if (!window.confirm(`Delete ${selected.length} selected operator(s)?`)) return;
		try {
			const res = await supermanApi.post<{ message: string }>('/api/v1/superman/operators/bulk-delete', {
				ids: selected
			});
			notify('success', res.message);
			selected = [];
			void loadOperators(1);
		} catch (err: unknown) {
			notify('error', err instanceof Error ? err.message : 'Unable to delete selected operators.');
		}
	}

	async function fetchAllForExport(): Promise<OperatorItem[]> {
		const q = buildQuery();
		q.set('export', '1');
		const res = await supermanApi.get<{ data: OperatorItem[] }>(`/api/v1/superman/operators?${q.toString()}`);
		return res.data ?? [];
	}

	const exportColumns: ExportColumn<OperatorItem>[] = [
		{ header: 'Country', getValue: (o) => o.country_name || '—' },
		{ header: 'Name', getValue: (o) => o.name },
		{ header: 'Codes', getValue: (o) => o.codes_text || (o.codes ?? []).join(', ') },
		{ header: 'Masking Price', getValue: (o) => (o.masking_price !== null ? `BDT ${Number(o.masking_price).toFixed(4)}` : '—') },
		{ header: 'Non-Masking Price', getValue: (o) => (o.non_masking_price !== null ? `BDT ${Number(o.non_masking_price).toFixed(4)}` : '—') },
		{ header: 'Active', getValue: (o) => (o.is_active ? 'Yes' : 'No') }
	];

	onMount(() => {
		void loadCountries();
		void loadOperators(1);
		return () => {
			clearTimeout(searchTimer);
			clearTimeout(flashTimer);
		};
	});
</script>

<svelte:window onclick={() => (showFilters = false)} />

<svelte:head>
	<title>Operators — Superman Administrator</title>
</svelte:head>

<div class="space-y-4">
	{#if flash}
		<div
			class="flex items-center justify-between rounded-lg border px-4 py-3 text-xs font-medium shadow-xs {flash.type === 'success'
				? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-200'
				: 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-800 dark:bg-rose-950/40 dark:text-rose-200'}"
		>
			<span>{flash.text}</span>
			<button type="button" onclick={() => (flash = null)} class="font-bold">✕</button>
		</div>
	{/if}

	<!-- Filament Header -->
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<span>Operators</span>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">List</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Operators</h1>
		</div>

		<div class="flex items-center gap-2">
			<ExportDropdown title="Operators" columns={exportColumns} getData={fetchAllForExport} disabled={loading} />
			<a
				href="/superman/operators/create"
				class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-600 bg-white px-3.5 py-2 text-xs font-semibold text-emerald-700 shadow-xs transition hover:bg-emerald-50 dark:border-emerald-500 dark:bg-gray-900 dark:text-emerald-400 dark:hover:bg-emerald-950/40"
			>
				New operator
			</a>
		</div>
	</div>

	<!-- Table Card -->
	<div class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-xs dark:border-gray-800 dark:bg-gray-900">
		<div class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 p-3.5 dark:border-gray-800">
			<div>
				{#if selected.length > 0}
					<button
						type="button"
						onclick={bulkDelete}
						class="inline-flex items-center gap-1.5 rounded-lg border border-rose-300 bg-rose-50 px-3 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-100 dark:border-rose-800 dark:bg-rose-950/40 dark:text-rose-300"
					>
						Delete selected ({selected.length})
					</button>
				{/if}
			</div>

			<div class="flex items-center gap-2">
				<div class="relative w-60 sm:w-64">
					<svg class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
					</svg>
					<input
						type="search"
						bind:value={search}
						oninput={debouncedSearch}
						placeholder="Search"
						class="w-full rounded-lg border border-gray-200 bg-white py-1.5 pl-9 pr-3 text-xs outline-none focus:border-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>

				<div class="relative" onclick={(e) => e.stopPropagation()}>
					<button
						type="button"
						onclick={() => (showFilters = !showFilters)}
						class="relative inline-flex h-8 w-8 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-600 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-300"
						title="Filters"
						aria-label="Filters"
					>
						<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z" />
						</svg>
						<span class="absolute -right-1.5 -top-1.5 flex h-4 w-4 items-center justify-center rounded-full bg-gray-100 text-[10px] font-bold text-gray-700 ring-1 ring-gray-300 dark:bg-gray-700 dark:text-gray-200">
							{activeFilterCount}
						</span>
					</button>

					{#if showFilters}
						<div class="absolute right-0 z-30 mt-2 w-64 rounded-xl border border-gray-200 bg-white p-4 shadow-xl dark:border-gray-700 dark:bg-gray-800">
							<div class="flex items-center justify-between border-b border-gray-100 pb-2 dark:border-gray-700">
								<span class="text-xs font-semibold text-gray-900 dark:text-white">Filters</span>
								{#if activeFilterCount > 0}
									<button
										type="button"
										onclick={() => {
											countryFilter = '';
											activeFilter = 'all';
											void loadOperators(1);
										}}
										class="text-[11px] font-semibold text-rose-600 hover:underline"
									>
										Reset
									</button>
								{/if}
							</div>
							<div class="mt-3 space-y-3">
								<div>
									<label for="op-country-filter" class="block text-[11px] font-medium text-gray-700 dark:text-gray-300">
										Country
									</label>
									<select
										id="op-country-filter"
										bind:value={countryFilter}
										onchange={() => void loadOperators(1)}
										class="mt-1 w-full rounded-lg border border-gray-200 bg-white px-2.5 py-1.5 text-xs dark:border-gray-700 dark:bg-gray-900 dark:text-white"
									>
										<option value="">All Countries</option>
										{#each countries as c}
											<option value={String(c.id)}>{c.name}</option>
										{/each}
									</select>
								</div>
								<div>
									<label for="op-active-filter" class="block text-[11px] font-medium text-gray-700 dark:text-gray-300">
										Active
									</label>
									<select
										id="op-active-filter"
										bind:value={activeFilter}
										onchange={() => void loadOperators(1)}
										class="mt-1 w-full rounded-lg border border-gray-200 bg-white px-2.5 py-1.5 text-xs dark:border-gray-700 dark:bg-gray-900 dark:text-white"
									>
										<option value="all">All</option>
										<option value="1">Active only</option>
										<option value="0">Inactive only</option>
									</select>
								</div>
							</div>
						</div>
					{/if}
				</div>
			</div>
		</div>

		{#if error}
			<div class="border-b border-rose-100 bg-rose-50 px-4 py-2.5 text-xs text-rose-700 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-300">{error}</div>
		{/if}

		<div class="overflow-x-auto">
			<table class="w-full text-left text-[13px]">
				<thead>
					<tr class="border-b border-gray-100 bg-gray-50/70 text-[10px] font-bold uppercase tracking-wider text-gray-500 dark:border-gray-800 dark:bg-gray-800/50 dark:text-gray-400">
						<th class="w-10 px-4 py-3">
							<input
								type="checkbox"
								checked={allOnPageSelected}
								onchange={toggleSelectAll}
								class="rounded border-gray-300 text-emerald-600 focus:ring-emerald-500"
								aria-label="Select all"
							/>
						</th>
						<th class="cursor-pointer select-none px-4 py-3" onclick={() => toggleSort('country_name')}>
							COUNTRY <span class="ml-0.5 text-gray-400">{sortKey === 'country_name' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none px-4 py-3" onclick={() => toggleSort('name')}>
							NAME <span class="ml-0.5 text-gray-400">{sortKey === 'name' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="px-4 py-3">CODES</th>
						<th class="px-4 py-3 text-right">MASKING RATE</th>
						<th class="px-4 py-3 text-right">NON-MASKING RATE</th>
						<th class="px-4 py-3 text-center">ACTIVE</th>
						<th class="px-4 py-3 text-right"></th>
					</tr>
				</thead>
				<tbody class="divide-y divide-gray-100 dark:divide-gray-800">
					{#if loading && operators.length === 0}
						<tr><td colspan={8} class="px-4 py-14 text-center text-xs text-gray-500">Loading operators…</td></tr>
					{:else if operators.length === 0}
						<tr><td colspan={8} class="px-4 py-14 text-center text-xs text-gray-500">No operators found.</td></tr>
					{:else}
						{#each operators as o (o.id)}
							<tr
								onclick={(e) => handleRowClick(o, e)}
								class="cursor-pointer transition-colors hover:bg-gray-50/80 dark:hover:bg-gray-800/40"
							>
								<td class="w-10 px-4 py-3.5 no-row-nav">
									<input
										type="checkbox"
										checked={selected.includes(o.id)}
										onchange={() => toggleSelected(o.id)}
										class="rounded border-gray-300 text-emerald-600 focus:ring-emerald-500"
										aria-label={`Select ${o.name}`}
									/>
								</td>
								<td class="px-4 py-3.5 text-gray-700 dark:text-gray-300">{o.country_name || '—'}</td>
								<td class="px-4 py-3.5 font-semibold text-gray-950 dark:text-white">{o.name}</td>
								<td class="px-4 py-3.5 font-mono text-xs text-gray-700 dark:text-gray-300">
									{o.codes_text || (o.codes ?? []).join(', ') || '—'}
								</td>
								<td class="px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{o.masking_price !== null ? `৳${Number(o.masking_price).toFixed(4)}` : '—'}
								</td>
								<td class="px-4 py-3.5 text-right tabular-nums text-gray-700 dark:text-gray-300">
									{o.non_masking_price !== null ? `৳${Number(o.non_masking_price).toFixed(4)}` : '—'}
								</td>
								<td class="px-4 py-3.5 text-center">
									{#if o.is_active}
										<svg class="mx-auto h-5 w-5 text-emerald-600 dark:text-emerald-400" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
											<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
										</svg>
									{:else}
										<svg class="mx-auto h-5 w-5 text-rose-500" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
											<path stroke-linecap="round" stroke-linejoin="round" d="m9.75 9.75 4.5 4.5m0-4.5-4.5 4.5M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
										</svg>
									{/if}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-right no-row-nav">
									<div class="inline-flex items-center justify-end gap-3 text-xs font-semibold">
										<a
											href={`/superman/operators/${o.id}`}
											class="inline-flex items-center gap-1 text-sky-600 hover:text-sky-700 dark:text-sky-400"
										>
											<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
												<path stroke-linecap="round" stroke-linejoin="round" d="M2.036 12.322a1.012 1.012 0 0 1 0-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178Z" />
												<path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" />
											</svg>
											View
										</a>
										<a
											href={`/superman/operators/${o.id}/edit`}
											class="inline-flex items-center gap-1 text-amber-600 hover:text-amber-700 dark:text-amber-400"
										>
											<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
												<path stroke-linecap="round" stroke-linejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0 1 15.75 21H5.25A2.25 2.25 0 0 1 3 18.75V8.25A2.25 2.25 0 0 1 5.25 6H10" />
											</svg>
											Edit
										</a>
									</div>
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</div>

		<Pagination
			{total}
			page={currentPage}
			{perPage}
			perPageOptions={[10, 25, 50, 100]}
			{loading}
			onPageChange={(p) => void loadOperators(p)}
			onPerPageChange={(size) => {
				perPage = size;
				void loadOperators(1);
			}}
		/>
	</div>
</div>
