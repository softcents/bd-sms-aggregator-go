<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';

	interface OperatorDetail {
		id: number;
		country_id: number;
		country_name: string;
		name: string;
		codes: string[];
		masking_price: number | null;
		non_masking_price: number | null;
		is_active: boolean;
	}

	interface CountryOpt {
		id: number;
		name: string;
	}

	const id = $derived(page.params.id);

	let operator = $state<OperatorDetail | null>(null);
	let countries = $state<CountryOpt[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let error = $state<string | null>(null);

	let countryId = $state('');
	let name = $state('');
	let codes = $state<string[]>([]);
	let codeInput = $state('');
	let maskingPrice = $state('');
	let nonMaskingPrice = $state('');
	let isActive = $state(true);

	function commitCodeInput() {
		const parts = codeInput
			.split(/[,\s]+/)
			.map((s) => s.trim())
			.filter(Boolean);
		if (parts.length > 0) {
			codes = [...new Set([...codes, ...parts])];
			codeInput = '';
		}
	}

	function removeCode(c: string) {
		codes = codes.filter((item) => item !== c);
	}

	async function load() {
		loading = true;
		error = null;
		try {
			const [opRes, cRes] = await Promise.all([
				supermanApi.get<{ data: OperatorDetail }>(`/api/v1/superman/operators/${id}`),
				supermanApi.get<{ data: CountryOpt[] }>('/api/v1/superman/countries?per_page=500')
			]);
			operator = opRes.data;
			countries = cRes.data ?? [];
			countryId = String(opRes.data.country_id);
			name = opRes.data.name;
			codes = [...(opRes.data.codes ?? [])];
			maskingPrice = opRes.data.masking_price !== null ? String(opRes.data.masking_price) : '';
			nonMaskingPrice = opRes.data.non_masking_price !== null ? String(opRes.data.non_masking_price) : '';
			isActive = opRes.data.is_active;
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load operator.';
		} finally {
			loading = false;
		}
	}

	async function save() {
		commitCodeInput();
		error = null;
		if (!countryId || !name.trim() || codes.length === 0) {
			error = 'Country, operator name, and at least one code are required.';
			return;
		}
		saving = true;
		try {
			await supermanApi.put(`/api/v1/superman/operators/${id}`, {
				country_id: Number(countryId),
				name: name.trim(),
				codes,
				masking_price: maskingPrice.trim() !== '' ? Number(maskingPrice) : null,
				non_masking_price: nonMaskingPrice.trim() !== '' ? Number(nonMaskingPrice) : null,
				is_active: isActive
			});
			await goto('/superman/operators');
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to update operator.';
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!operator || !window.confirm(`Delete operator "${operator.name}"?`)) return;
		deleting = true;
		try {
			await supermanApi.delete(`/api/v1/superman/operators/${id}`);
			await goto('/superman/operators');
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to delete operator.';
			deleting = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head>
	<title>Edit Operator — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<a href="/superman/operators" class="hover:text-gray-800 dark:hover:text-gray-200">Operators</a>
				<span class="text-gray-400">›</span>
				<a href={`/superman/operators/${id}`} class="hover:text-gray-800 dark:hover:text-gray-200">{operator?.name || '…'}</a>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">Edit</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Edit Operator</h1>
		</div>

		{#if operator}
			<button
				type="button"
				onclick={handleDelete}
				disabled={deleting}
				class="inline-flex items-center gap-1.5 rounded-lg border border-rose-300 bg-white px-3.5 py-2 text-xs font-semibold text-rose-600 shadow-xs hover:bg-rose-50 disabled:opacity-50 dark:border-rose-800 dark:bg-gray-900 dark:text-rose-400"
			>
				Delete
			</button>
		{/if}
	</div>

	{#if loading}
		<div class="py-16 text-center text-xs text-gray-500">Loading operator…</div>
	{:else if error && !operator}
		<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs text-rose-800">{error}</div>
	{:else if operator}
		{#if error}
			<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs font-medium text-rose-800">{error}</div>
		{/if}

		<form
			onsubmit={(e) => {
				e.preventDefault();
				void save();
			}}
			class="space-y-5"
		>
			<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
				<h2 class="border-b border-gray-100 pb-3 text-base font-bold text-gray-950 dark:border-gray-800 dark:text-white">
					Details
				</h2>

				<div class="mt-5 grid grid-cols-1 gap-5 sm:grid-cols-2">
					<div>
						<label for="oe-country" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
							Country <span class="text-rose-500">*</span>
						</label>
						<select
							id="oe-country"
							bind:value={countryId}
							required
							class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
						>
							<option value="">Select a country</option>
							{#each countries as c}
								<option value={String(c.id)}>{c.name}</option>
							{/each}
						</select>
					</div>

					<div>
						<label for="oe-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
							Name <span class="text-rose-500">*</span>
						</label>
						<input
							id="oe-name"
							type="text"
							bind:value={name}
							required
							maxlength="255"
							class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
						/>
					</div>

					<div class="sm:col-span-2">
						<label for="oe-codes" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
							Codes <span class="text-rose-500">*</span>
						</label>
						<div class="mt-1.5 min-h-[42px] w-full rounded-lg border border-gray-300 bg-white p-2 dark:border-gray-700 dark:bg-gray-800">
							<div class="flex flex-wrap items-center gap-1.5">
								{#each codes as c}
									<span class="inline-flex items-center gap-1 rounded-md bg-emerald-50 px-2 py-0.5 font-mono text-xs font-semibold text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-300">
										{c}
										<button type="button" onclick={() => removeCode(c)} class="text-emerald-600 hover:text-emerald-900">×</button>
									</span>
								{/each}
								<input
									id="oe-codes"
									type="text"
									bind:value={codeInput}
									onkeydown={(e) => {
										if (e.key === 'Enter' || e.key === ',') {
											e.preventDefault();
											commitCodeInput();
										}
									}}
									onblur={commitCodeInput}
									placeholder="Add code and press Enter"
									class="min-w-[160px] flex-1 bg-transparent text-xs text-gray-900 outline-none dark:text-white"
								/>
							</div>
						</div>
					</div>

					<div>
						<span class="block text-xs font-semibold text-gray-800 dark:text-gray-200">Is active</span>
						<label class="mt-2 inline-flex cursor-pointer items-center gap-2.5">
							<input
								type="checkbox"
								bind:checked={isActive}
								class="h-4 w-4 rounded border-gray-300 text-emerald-600 focus:ring-emerald-500"
							/>
							<span class="text-xs text-gray-700 dark:text-gray-300">{isActive ? 'Active' : 'Inactive'}</span>
						</label>
					</div>
				</div>
			</div>

			<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
				<div class="border-b border-gray-100 pb-3 dark:border-gray-800">
					<h2 class="text-base font-bold text-gray-950 dark:text-white">Default rates</h2>
					<p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
						Per-SMS-part rate. Leave blank to require a per-user override before pricing.
					</p>
				</div>
				<div class="mt-5 grid grid-cols-1 gap-5 sm:grid-cols-2">
					<div>
						<label for="oe-masking" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
							Masking price (per part)
						</label>
						<div class="mt-1.5 flex items-center rounded-lg border border-gray-300 bg-white focus-within:border-emerald-500 focus-within:ring-1 focus-within:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800">
							<span class="border-r border-gray-200 px-3 py-2 text-xs font-semibold text-gray-500 dark:border-gray-700">৳</span>
							<input
								id="oe-masking"
								type="number"
								step="0.0001"
								min="0"
								bind:value={maskingPrice}
								class="w-full bg-transparent px-3 py-2 text-xs text-gray-900 outline-none dark:text-white"
							/>
						</div>
					</div>
					<div>
						<label for="oe-nonmasking" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
							Non-masking price (per part)
						</label>
						<div class="mt-1.5 flex items-center rounded-lg border border-gray-300 bg-white focus-within:border-emerald-500 focus-within:ring-1 focus-within:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800">
							<span class="border-r border-gray-200 px-3 py-2 text-xs font-semibold text-gray-500 dark:border-gray-700">৳</span>
							<input
								id="oe-nonmasking"
								type="number"
								step="0.0001"
								min="0"
								bind:value={nonMaskingPrice}
								class="w-full bg-transparent px-3 py-2 text-xs text-gray-900 outline-none dark:text-white"
							/>
						</div>
					</div>
				</div>
			</div>

			<div class="flex items-center gap-3">
				<button
					type="submit"
					disabled={saving}
					class="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white shadow-xs transition hover:bg-emerald-700 disabled:opacity-50"
				>
					{saving ? 'Saving…' : 'Save changes'}
				</button>
				<a
					href="/superman/operators"
					class="rounded-lg border border-gray-300 bg-white px-3.5 py-2 text-xs font-semibold text-gray-700 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
				>
					Cancel
				</a>
			</div>
		</form>
	{/if}
</div>
