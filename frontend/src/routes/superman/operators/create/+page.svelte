<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';

	interface CountryOpt {
		id: number;
		name: string;
		is_active: boolean;
	}

	let countries = $state<CountryOpt[]>([]);
	let loadingOptions = $state(true);

	let countryId = $state('');
	let name = $state('');
	let codes = $state<string[]>([]);
	let codeInput = $state('');
	let maskingPrice = $state('');
	let nonMaskingPrice = $state('');
	let isActive = $state(true);

	let submitting = $state(false);
	let error = $state<string | null>(null);
	let flash = $state<string | null>(null);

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

	async function loadCountries() {
		loadingOptions = true;
		try {
			const res = await supermanApi.get<{ data: CountryOpt[] }>('/api/v1/superman/countries?is_active=1&per_page=500');
			countries = res.data ?? [];
			if (countries.length === 1 && !countryId) {
				countryId = String(countries[0].id);
			}
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load countries.';
		} finally {
			loadingOptions = false;
		}
	}

	async function submit(createAnother = false) {
		commitCodeInput();
		error = null;
		flash = null;
		if (!countryId) {
			error = 'The country field is required.';
			return;
		}
		if (!name.trim()) {
			error = 'The operator name field is required.';
			return;
		}
		if (codes.length === 0) {
			error = 'At least one operator prefix code is required.';
			return;
		}

		submitting = true;
		try {
			await supermanApi.post('/api/v1/superman/operators', {
				country_id: Number(countryId),
				name: name.trim(),
				codes,
				masking_price: maskingPrice.trim() !== '' ? Number(maskingPrice) : null,
				non_masking_price: nonMaskingPrice.trim() !== '' ? Number(nonMaskingPrice) : null,
				is_active: isActive
			});
			if (createAnother) {
				flash = 'Operator created successfully.';
				name = '';
				codes = [];
				codeInput = '';
				maskingPrice = '';
				nonMaskingPrice = '';
				isActive = true;
			} else {
				await goto('/superman/operators');
			}
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to create operator.';
		} finally {
			submitting = false;
		}
	}

	onMount(() => {
		void loadCountries();
	});
</script>

<svelte:head>
	<title>Create Operator — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div>
		<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
			<a href="/superman/operators" class="hover:text-gray-800 dark:hover:text-gray-200">Operators</a>
			<span class="text-gray-400">›</span>
			<span class="font-medium text-gray-700 dark:text-gray-300">Create</span>
		</nav>
		<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Create Operator</h1>
	</div>

	{#if flash}
		<div class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-medium text-emerald-800">
			{flash}
		</div>
	{/if}
	{#if error}
		<div class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-medium text-rose-800">
			{error}
		</div>
	{/if}

	<form
		onsubmit={(e) => {
			e.preventDefault();
			void submit(false);
		}}
		class="space-y-5"
	>
		<!-- Details Section -->
		<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
			<h2 class="border-b border-gray-100 pb-3 text-base font-bold text-gray-950 dark:border-gray-800 dark:text-white">
				Details
			</h2>

			<div class="mt-5 grid grid-cols-1 gap-5 sm:grid-cols-2">
				<div>
					<label for="op-country" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Country <span class="text-rose-500">*</span>
					</label>
					<select
						id="op-country"
						bind:value={countryId}
						required
						disabled={loadingOptions}
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					>
						<option value="">Select a country</option>
						{#each countries as c}
							<option value={String(c.id)}>{c.name}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="op-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="op-name"
						type="text"
						bind:value={name}
						required
						maxlength="255"
						placeholder="Grameenphone"
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>

				<div class="sm:col-span-2">
					<label for="op-codes" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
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
								id="op-codes"
								type="text"
								bind:value={codeInput}
								onkeydown={(e) => {
									if (e.key === 'Enter' || e.key === ',') {
										e.preventDefault();
										commitCodeInput();
									}
								}}
								onblur={commitCodeInput}
								placeholder={codes.length === 0 ? '17, 13' : 'Add code and press Enter'}
								class="min-w-[160px] flex-1 bg-transparent text-xs text-gray-900 outline-none dark:text-white"
							/>
						</div>
					</div>
					<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
						Operator codes used in phone numbers (digits only, e.g. 17 for GP).
					</p>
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

		<!-- Default Rates Section -->
		<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
			<div class="border-b border-gray-100 pb-3 dark:border-gray-800">
				<h2 class="text-base font-bold text-gray-950 dark:text-white">Default rates</h2>
				<p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
					Per-SMS-part rate. Leave blank to require a per-user override before pricing.
				</p>
			</div>

			<div class="mt-5 grid grid-cols-1 gap-5 sm:grid-cols-2">
				<div>
					<label for="op-masking" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Masking price (per part)
					</label>
					<div class="mt-1.5 flex items-center rounded-lg border border-gray-300 bg-white focus-within:border-emerald-500 focus-within:ring-1 focus-within:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800">
						<span class="border-r border-gray-200 px-3 py-2 text-xs font-semibold text-gray-500 dark:border-gray-700">৳</span>
						<input
							id="op-masking"
							type="number"
							step="0.0001"
							min="0"
							bind:value={maskingPrice}
							placeholder="0.5000"
							class="w-full bg-transparent px-3 py-2 text-xs text-gray-900 outline-none dark:text-white"
						/>
					</div>
				</div>

				<div>
					<label for="op-nonmasking" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Non-masking price (per part)
					</label>
					<div class="mt-1.5 flex items-center rounded-lg border border-gray-300 bg-white focus-within:border-emerald-500 focus-within:ring-1 focus-within:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800">
						<span class="border-r border-gray-200 px-3 py-2 text-xs font-semibold text-gray-500 dark:border-gray-700">৳</span>
						<input
							id="op-nonmasking"
							type="number"
							step="0.0001"
							min="0"
							bind:value={nonMaskingPrice}
							placeholder="0.2500"
							class="w-full bg-transparent px-3 py-2 text-xs text-gray-900 outline-none dark:text-white"
						/>
					</div>
				</div>
			</div>
		</div>

		<div class="flex flex-wrap items-center gap-3">
			<button
				type="submit"
				disabled={submitting}
				class="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white shadow-xs transition hover:bg-emerald-700 disabled:opacity-50"
			>
				{submitting ? 'Creating…' : 'Create'}
			</button>
			<button
				type="button"
				onclick={() => void submit(true)}
				disabled={submitting}
				class="rounded-lg border border-gray-300 bg-white px-3.5 py-2 text-xs font-semibold text-gray-700 shadow-xs hover:bg-gray-50 disabled:opacity-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
			>
				Create & create another
			</button>
			<a
				href="/superman/operators"
				class="rounded-lg px-3.5 py-2 text-xs font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400"
			>
				Cancel
			</a>
		</div>
	</form>
</div>
