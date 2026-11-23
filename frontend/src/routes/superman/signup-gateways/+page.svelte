<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';
	import ExportDropdown from '$lib/components/common/ExportDropdown.svelte';
	import Pagination from '$lib/components/common/Pagination.svelte';
	import type { ExportColumn } from '$lib/utils/export.js';

	interface SignupGatewayItem {
		id: number;
		name: string;
		endpoint_url: string;
		http_method: string;
		has_bearer_token: boolean;
		sender_id: string;
		body_template: string;
		phone_format: string;
		timeout_seconds: number;
		priority: number;
		is_active: boolean;
		created_at: string;
		updated_at: string;
	}

	let gateways = $state<SignupGatewayItem[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let flash = $state<{ type: 'success' | 'error'; text: string } | null>(null);
	let flashTimer: ReturnType<typeof setTimeout> | undefined;

	let search = $state('');
	let sortKey = $state('priority');
	let sortDir = $state<'asc' | 'desc'>('asc');
	let currentPage = $state(1);
	let perPage = $state(10);
	let total = $state(0);

	let showColumnsMenu = $state(false);
	let showUpdatedAt = $state(false);
	let activeMenuId = $state<number | null>(null);
	let selected = $state<number[]>([]);

	let allOnPageSelected = $derived(
		gateways.length > 0 && gateways.every((g) => selected.includes(g.id))
	);

	let requestSeq = 0;
	let searchTimer: ReturnType<typeof setTimeout> | undefined;

	function notify(type: 'success' | 'error', text: string) {
		flash = { type, text };
		clearTimeout(flashTimer);
		flashTimer = setTimeout(() => (flash = null), 5000);
	}

	function priorityBadge(p: number): string {
		if (p === 1) return 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300';
		if (p === 2) return 'border-sky-200 bg-sky-50 text-sky-700 dark:border-sky-800/60 dark:bg-sky-950/40 dark:text-sky-300';
		if (p === 3) return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800/60 dark:bg-amber-950/40 dark:text-amber-300';
		return 'border-gray-200 bg-gray-100 text-gray-700 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-300';
	}

	function fmtDate(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return iso;
		return d.toLocaleDateString('en-GB', {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit',
			hour12: true
		});
	}

	function truncate(text: string, limit = 40): string {
		if (!text) return '—';
		return text.length > limit ? `${text.slice(0, limit)}…` : text;
	}

	function buildQuery(): URLSearchParams {
		const q = new URLSearchParams();
		if (search.trim()) q.set('search', search.trim());
		q.set('sort', sortKey);
		q.set('dir', sortDir);
		return q;
	}

	async function loadGateways(targetPage = currentPage) {
		const seq = ++requestSeq;
		currentPage = targetPage;
		loading = true;
		error = null;
		try {
			const q = buildQuery();
			q.set('page', String(targetPage));
			q.set('per_page', String(perPage));
			const res = await supermanApi.get<{
				data: SignupGatewayItem[];
				meta?: { page: number; per_page: number; total: number };
			}>(`/api/v1/superman/signup-gateways?${q.toString()}`);
			if (seq !== requestSeq) return;
			gateways = res.data ?? [];
			total = res.meta?.total ?? gateways.length;
		} catch (err: unknown) {
			if (seq !== requestSeq) return;
			error = err instanceof Error ? err.message : 'Failed to load signup register gateways.';
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function debouncedSearch() {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => void loadGateways(1), 300);
	}

	function toggleSort(key: string) {
		if (sortKey === key) {
			sortDir = sortDir === 'asc' ? 'desc' : 'asc';
		} else {
			sortKey = key;
			sortDir = 'asc';
		}
		void loadGateways(1);
	}

	function toggleSelectAll() {
		if (allOnPageSelected) {
			selected = selected.filter((id) => !gateways.some((g) => g.id === id));
		} else {
			selected = [...new Set([...selected, ...gateways.map((g) => g.id)])];
		}
	}

	function toggleSelected(id: number) {
		selected = selected.includes(id) ? selected.filter((v) => v !== id) : [...selected, id];
	}

	function handleRowClick(g: SignupGatewayItem, e: MouseEvent) {
		const target = e.target as HTMLElement;
		if (target.closest('a, button, input, .no-row-nav')) return;
		void goto(`/superman/signup-gateways/${g.id}`);
	}

	async function handleDeleteSingle(g: SignupGatewayItem) {
		activeMenuId = null;
		if (!window.confirm(`Delete signup register gateway "${g.name}"?`)) return;
		try {
			await supermanApi.delete(`/api/v1/superman/signup-gateways/${g.id}`);
			notify('success', 'Signup register gateway deleted.');
			void loadGateways(1);
		} catch (err: unknown) {
			notify('error', err instanceof Error ? err.message : 'Unable to delete signup register gateway.');
		}
	}

	async function bulkDelete() {
		if (selected.length === 0) return;
		if (!window.confirm(`Delete ${selected.length} selected signup register gateway(s)?`)) return;
		try {
			const res = await supermanApi.post<{ message: string }>('/api/v1/superman/signup-gateways/bulk-delete', {
				ids: selected
			});
			notify('success', res.message);
			selected = [];
			void loadGateways(1);
		} catch (err: unknown) {
			notify('error', err instanceof Error ? err.message : 'Unable to delete selected gateways.');
		}
	}

	async function fetchAllForExport(): Promise<SignupGatewayItem[]> {
		const q = buildQuery();
		q.set('export', '1');
		const res = await supermanApi.get<{ data: SignupGatewayItem[] }>(
			`/api/v1/superman/signup-gateways?${q.toString()}`
		);
		return res.data ?? [];
	}

	const exportColumns: ExportColumn<SignupGatewayItem>[] = [
		{ header: 'Priority', getValue: (g) => `Priority ${g.priority}` },
		{ header: 'Name', getValue: (g) => g.name },
		{ header: 'Endpoint', getValue: (g) => g.endpoint_url },
		{ header: 'Method', getValue: (g) => g.http_method },
		{ header: 'Sender', getValue: (g) => g.sender_id },
		{ header: 'Active', getValue: (g) => (g.is_active ? 'Yes' : 'No') }
	];

	function closeMenus() {
		showColumnsMenu = false;
		activeMenuId = null;
	}

	onMount(() => {
		void loadGateways(1);
		return () => {
			clearTimeout(searchTimer);
			clearTimeout(flashTimer);
		};
	});
</script>

<svelte:window onclick={closeMenus} />

<svelte:head>
	<title>Signup Register Gateways — Superman Administrator</title>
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
				<span>Signup Register Gateways</span>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">List</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">
				Signup Register Gateways
			</h1>
		</div>

		<div class="flex items-center gap-2">
			<ExportDropdown
				title="Signup Register Gateways"
				columns={exportColumns}
				getData={fetchAllForExport}
				disabled={loading}
			/>
			<a
				href="/superman/signup-gateways/create"
				class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-600 bg-white px-3.5 py-2 text-xs font-semibold text-emerald-700 shadow-xs transition hover:bg-emerald-50 dark:border-emerald-500 dark:bg-gray-900 dark:text-emerald-400 dark:hover:bg-emerald-950/40"
			>
				New signup register gateway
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
						class="inline-flex items-center gap-1.5 rounded-lg border border-rose-300 bg-rose-50 px-3 py-1.5 text-xs font-semibold text-rose-700 hover:bg-rose-100"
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
						onclick={() => (showColumnsMenu = !showColumnsMenu)}
						class="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-gray-200 bg-white text-gray-500 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-300"
						title="Toggle columns"
						aria-label="Toggle columns"
					>
						<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" d="M9 4.5v15m6-15v15m-10.875 0h15.75c.621 0 1.125-.504 1.125-1.125V5.625c0-.621-.504-1.125-1.125-1.125H4.125C3.504 4.5 3 5.004 3 5.625v12.75c0 .621.504 1.125 1.125 1.125Z" />
						</svg>
					</button>
					{#if showColumnsMenu}
						<div class="absolute right-0 z-30 mt-2 w-44 rounded-xl border border-gray-200 bg-white p-3 shadow-xl dark:border-gray-700 dark:bg-gray-800">
							<label class="flex cursor-pointer items-center gap-2 text-xs text-gray-700 dark:text-gray-200">
								<input type="checkbox" bind:checked={showUpdatedAt} class="rounded border-gray-300 text-emerald-600 focus:ring-emerald-500" />
								<span>Last Updated</span>
							</label>
						</div>
					{/if}
				</div>
			</div>
		</div>

		{#if error}
			<div class="border-b border-rose-100 bg-rose-50 px-4 py-2.5 text-xs text-rose-700">{error}</div>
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
						<th class="cursor-pointer select-none px-4 py-3" onclick={() => toggleSort('priority')}>
							PRIORITY <span class="ml-0.5 text-gray-400">{sortKey === 'priority' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						<th class="cursor-pointer select-none px-4 py-3" onclick={() => toggleSort('name')}>NAME</th>
						<th class="px-4 py-3">ENDPOINT</th>
						<th class="px-4 py-3">METHOD</th>
						<th class="px-4 py-3">SENDER</th>
						<th class="cursor-pointer select-none px-4 py-3 text-center" onclick={() => toggleSort('is_active')}>
							ACTIVE <span class="ml-0.5 text-gray-400">{sortKey === 'is_active' ? (sortDir === 'asc' ? '▲' : '▼') : '⌄'}</span>
						</th>
						{#if showUpdatedAt}
							<th class="px-4 py-3">LAST UPDATED</th>
						{/if}
						<th class="px-4 py-3 text-right"></th>
					</tr>
				</thead>
				<tbody class="divide-y divide-gray-100 dark:divide-gray-800">
					{#if loading && gateways.length === 0}
						<tr><td colspan={showUpdatedAt ? 9 : 8} class="px-4 py-14 text-center text-xs text-gray-500">Loading signup register gateways…</td></tr>
					{:else if gateways.length === 0}
						<tr><td colspan={showUpdatedAt ? 9 : 8} class="px-4 py-14 text-center text-xs text-gray-500">No signup register gateways configured.</td></tr>
					{:else}
						{#each gateways as g (g.id)}
							<tr
								onclick={(e) => handleRowClick(g, e)}
								class="cursor-pointer transition-colors hover:bg-gray-50/80 dark:hover:bg-gray-800/40"
							>
								<td class="w-10 px-4 py-3.5 no-row-nav">
									<input
										type="checkbox"
										checked={selected.includes(g.id)}
										onchange={() => toggleSelected(g.id)}
										class="rounded border-gray-300 text-emerald-600 focus:ring-emerald-500"
										aria-label={`Select ${g.name}`}
									/>
								</td>
								<td class="whitespace-nowrap px-4 py-3.5">
									<span class="inline-flex rounded-md border px-2 py-0.5 text-xs font-semibold {priorityBadge(g.priority)}">
										Priority {g.priority}
									</span>
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 font-bold text-gray-950 dark:text-white">{g.name}</td>
								<td class="whitespace-nowrap px-4 py-3.5 text-gray-700 dark:text-gray-300" title={g.endpoint_url}>
									{truncate(g.endpoint_url, 40)}
								</td>
								<td class="whitespace-nowrap px-4 py-3.5">
									<span class="inline-flex rounded-md border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-xs font-semibold text-emerald-700 dark:border-emerald-800/60 dark:bg-emerald-950/40 dark:text-emerald-300">
										{g.http_method}
									</span>
								</td>
								<td class="whitespace-nowrap px-4 py-3.5 font-mono text-xs text-gray-700 dark:text-gray-300">
									{g.sender_id}
								</td>
								<td class="px-4 py-3.5 text-center">
									{#if g.is_active}
										<svg class="mx-auto h-5 w-5 text-emerald-600 dark:text-emerald-400" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
											<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
										</svg>
									{:else}
										<svg class="mx-auto h-5 w-5 text-rose-500" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
											<path stroke-linecap="round" stroke-linejoin="round" d="m9.75 9.75 4.5 4.5m0-4.5-4.5 4.5M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
										</svg>
									{/if}
								</td>
								{#if showUpdatedAt}
									<td class="whitespace-nowrap px-4 py-3.5 text-xs text-gray-500">{fmtDate(g.updated_at)}</td>
								{/if}
								<td class="whitespace-nowrap px-4 py-3.5 text-right no-row-nav">
									<div class="inline-flex items-center justify-end gap-3 text-xs font-semibold">
										<a
											href={`/superman/signup-gateways/${g.id}`}
											class="inline-flex items-center gap-1 text-sky-600 hover:text-sky-700 dark:text-sky-400"
										>
											<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
												<path stroke-linecap="round" stroke-linejoin="round" d="M2.036 12.322a1.012 1.012 0 0 1 0-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178Z" />
												<path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" />
											</svg>
											View
										</a>
										<a
											href={`/superman/signup-gateways/${g.id}/edit`}
											class="inline-flex items-center gap-1 text-amber-600 hover:text-amber-700 dark:text-amber-400"
										>
											<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
												<path stroke-linecap="round" stroke-linejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Z" />
											</svg>
											Edit
										</a>
										<div class="relative" onclick={(e) => e.stopPropagation()}>
											<button
												type="button"
												onclick={() => (activeMenuId = activeMenuId === g.id ? null : g.id)}
												class="inline-flex h-7 w-7 items-center justify-center rounded-lg border border-emerald-500/70 text-emerald-700 hover:bg-emerald-50 dark:text-emerald-400 dark:hover:bg-emerald-950/40"
												aria-label="More actions"
											>
												<svg class="h-4 w-4" fill="currentColor" viewBox="0 0 20 20">
													<path d="M10 6a2 2 0 110-4 2 2 0 010 4zM10 12a2 2 0 110-4 2 2 0 010 4zM10 18a2 2 0 110-4 2 2 0 010 4z" />
												</svg>
											</button>
											{#if activeMenuId === g.id}
												<div class="absolute right-0 z-30 mt-1 w-36 rounded-lg border border-gray-200 bg-white py-1 text-left shadow-lg dark:border-gray-700 dark:bg-gray-800">
													<a href={`/superman/signup-gateways/${g.id}`} class="block px-3 py-1.5 text-xs text-gray-700 hover:bg-gray-50 dark:text-gray-200 dark:hover:bg-gray-700">View</a>
													<a href={`/superman/signup-gateways/${g.id}/edit`} class="block px-3 py-1.5 text-xs text-gray-700 hover:bg-gray-50 dark:text-gray-200 dark:hover:bg-gray-700">Edit</a>
													<button
														type="button"
														onclick={() => handleDeleteSingle(g)}
														class="block w-full px-3 py-1.5 text-left text-xs text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/30"
													>
														Delete
													</button>
												</div>
											{/if}
										</div>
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
			onPageChange={(p) => void loadGateways(p)}
			onPerPageChange={(size) => {
				perPage = size;
				void loadGateways(1);
			}}
		/>
	</div>
</div>
