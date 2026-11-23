<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { supermanApi } from '$lib/superman-api.js';

	interface OperatorDetail {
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

	const id = $derived(page.params.id);

	let operator = $state<OperatorDetail | null>(null);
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
			const res = await supermanApi.get<{ data: OperatorDetail }>(`/api/v1/superman/operators/${id}`);
			operator = res.data;
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load operator.';
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head>
	<title>View Operator — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<a href="/superman/operators" class="hover:text-gray-800 dark:hover:text-gray-200">Operators</a>
				<span class="text-gray-400">›</span>
				<span>{operator?.name || '…'}</span>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">View</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">View Operator</h1>
		</div>

		{#if operator}
			<a
				href={`/superman/operators/${operator.id}/edit`}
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
		<div class="py-16 text-center text-xs text-gray-500">Loading operator details…</div>
	{:else if error}
		<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs font-medium text-rose-800">{error}</div>
	{:else if operator}
		<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
			<h2 class="border-b border-gray-100 pb-3 text-base font-bold text-gray-950 dark:border-gray-800 dark:text-white">
				Details
			</h2>

			<div class="mt-5 grid grid-cols-1 gap-6 sm:grid-cols-2">
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Country</span>
					<a
						href={`/superman/countries/${operator.country_id}`}
						class="mt-1 block text-sm font-semibold text-emerald-700 hover:underline dark:text-emerald-400"
					>
						{operator.country_name || '—'}
					</a>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Name</span>
					<span class="mt-1 block text-sm font-bold text-gray-950 dark:text-white">{operator.name}</span>
				</div>
				<div class="sm:col-span-2">
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Codes</span>
					<div class="mt-1.5 flex flex-wrap gap-1.5">
						{#if operator.codes && operator.codes.length > 0}
							{#each operator.codes as c}
								<span class="rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 font-mono text-xs font-semibold text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-300">
									{c}
								</span>
							{/each}
						{:else}
							<span class="text-xs text-gray-400">—</span>
						{/if}
					</div>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Active</span>
					<div class="mt-1 inline-flex items-center gap-1.5 text-xs font-semibold {operator.is_active ? 'text-emerald-600' : 'text-rose-600'}">
						{operator.is_active ? 'Active' : 'Inactive'}
					</div>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Last Updated</span>
					<span class="mt-1 block text-xs text-gray-700 dark:text-gray-300">{fmtDate(operator.updated_at)}</span>
				</div>
			</div>
		</div>

		<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
			<h2 class="border-b border-gray-100 pb-3 text-base font-bold text-gray-950 dark:border-gray-800 dark:text-white">
				Default rates
			</h2>
			<div class="mt-5 grid grid-cols-1 gap-6 sm:grid-cols-2">
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Masking (per part)</span>
					<span class="mt-1 block text-sm font-semibold tabular-nums text-gray-950 dark:text-white">
						{operator.masking_price !== null ? `৳${Number(operator.masking_price).toFixed(4)}` : '—'}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Non-masking (per part)</span>
					<span class="mt-1 block text-sm font-semibold tabular-nums text-gray-950 dark:text-white">
						{operator.non_masking_price !== null ? `৳${Number(operator.non_masking_price).toFixed(4)}` : '—'}
					</span>
				</div>
			</div>
		</div>

		<div>
			<a href="/superman/operators" class="text-xs font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400">
				← Back to Operators
			</a>
		</div>
	{/if}
</div>
