<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';

	interface CountryDetail {
		id: number;
		name: string;
		code: string;
		iso_alpha2: string;
		iso2: string;
		operators_count: number;
		is_active: boolean;
		created_at: string;
		updated_at: string;
	}

	interface RelatedOperator {
		id: number;
		name: string;
		codes: string[];
		is_active: boolean;
	}

	const id = $derived(page.params.id);

	let country = $state<CountryDetail | null>(null);
	let operators = $state<RelatedOperator[]>([]);
	let loading = $state(true);
	let error = $state<string | null>(null);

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

	async function load() {
		loading = true;
		error = null;
		try {
			const res = await supermanApi.get<{ data: CountryDetail; operators?: RelatedOperator[] }>(
				`/api/v1/superman/countries/${id}`
			);
			country = res.data;
			operators = res.operators ?? [];
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load country.';
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head>
	<title>View Country — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<a href="/superman/countries" class="hover:text-gray-800 dark:hover:text-gray-200">Countries</a>
				<span class="text-gray-400">›</span>
				<span>{country?.name || '…'}</span>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">View</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">View Country</h1>
		</div>

		{#if country}
			<a
				href={`/superman/countries/${country.id}/edit`}
				class="inline-flex items-center gap-1.5 rounded-lg border border-emerald-600 bg-white px-3.5 py-2 text-xs font-semibold text-emerald-700 shadow-xs transition hover:bg-emerald-50 dark:border-emerald-500 dark:bg-gray-900 dark:text-emerald-400"
			>
				<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Z" />
				</svg>
				Edit
			</a>
		{/if}
	</div>

	{#if loading}
		<div class="py-16 text-center text-xs text-gray-500">Loading country details…</div>
	{:else if error}
		<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs font-medium text-rose-800">{error}</div>
	{:else if country}
		<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
			<div class="border-b border-gray-100 pb-4 dark:border-gray-800">
				<h2 class="text-base font-bold text-gray-950 dark:text-white">Details</h2>
			</div>

			<div class="mt-5 grid grid-cols-1 gap-6 sm:grid-cols-2">
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Name</span>
					<span class="mt-1 block text-sm font-bold text-gray-950 dark:text-white">{country.name}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Code</span>
					<span class="mt-1 inline-flex rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 font-mono text-xs font-semibold text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-300">
						{country.code}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">ISO Alpha-2</span>
					<span class="mt-1 block font-mono text-sm uppercase text-gray-900 dark:text-gray-100">
						{country.iso_alpha2 || country.iso2 || '—'}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Active</span>
					<div class="mt-1 inline-flex items-center gap-1.5 text-xs font-semibold {country.is_active ? 'text-emerald-600' : 'text-rose-600'}">
						{#if country.is_active}
							<svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
							</svg>
							Active
						{:else}
							<svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke-width="1.8" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" d="m9.75 9.75 4.5 4.5m0-4.5-4.5 4.5M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
							</svg>
							Inactive
						{/if}
					</div>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Operators</span>
					<span class="mt-1 block text-sm font-semibold text-gray-900 dark:text-gray-100">{country.operators_count}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Last Updated</span>
					<span class="mt-1 block text-xs text-gray-700 dark:text-gray-300">{fmtDate(country.updated_at)}</span>
				</div>
			</div>
		</div>

		{#if operators.length > 0}
			<div class="overflow-hidden rounded-2xl border border-gray-200 bg-white shadow-xs dark:border-gray-800 dark:bg-gray-900">
				<div class="border-b border-gray-100 px-6 py-4 dark:border-gray-800">
					<h2 class="text-sm font-bold text-gray-950 dark:text-white">Operators ({operators.length})</h2>
				</div>
				<table class="w-full text-left text-xs">
					<thead>
						<tr class="border-b border-gray-100 bg-gray-50/70 text-[10px] font-bold uppercase tracking-wider text-gray-500 dark:border-gray-800 dark:bg-gray-800/50">
							<th class="px-6 py-3">Name</th>
							<th class="px-6 py-3">Codes</th>
							<th class="px-6 py-3 text-right">Active</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-gray-100 dark:divide-gray-800">
						{#each operators as op (op.id)}
							<tr
								onclick={() => void goto(`/superman/operators/${op.id}`)}
								class="cursor-pointer hover:bg-gray-50/70 dark:hover:bg-gray-800/40"
							>
								<td class="px-6 py-3 font-semibold text-gray-900 dark:text-white">{op.name}</td>
								<td class="px-6 py-3 font-mono text-gray-600 dark:text-gray-300">{op.codes.join(', ') || '—'}</td>
								<td class="px-6 py-3 text-right font-semibold {op.is_active ? 'text-emerald-600' : 'text-gray-400'}">
									{op.is_active ? 'Active' : 'Inactive'}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}

		<div>
			<a href="/superman/countries" class="text-xs font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400">
				← Back to Countries
			</a>
		</div>
	{/if}
</div>
