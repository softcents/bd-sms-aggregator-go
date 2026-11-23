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
		is_active: boolean;
	}

	const id = $derived(page.params.id);

	let country = $state<CountryDetail | null>(null);
	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let error = $state<string | null>(null);

	let name = $state('');
	let code = $state('');
	let isoAlpha2 = $state('');
	let isActive = $state(true);

	async function load() {
		loading = true;
		error = null;
		try {
			const res = await supermanApi.get<{ data: CountryDetail }>(`/api/v1/superman/countries/${id}`);
			country = res.data;
			name = res.data.name;
			code = res.data.code;
			isoAlpha2 = res.data.iso_alpha2 || res.data.iso2 || '';
			isActive = res.data.is_active;
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load country.';
		} finally {
			loading = false;
		}
	}

	async function save() {
		error = null;
		if (!name.trim() || !code.trim()) {
			error = 'Name and country code are required.';
			return;
		}
		saving = true;
		try {
			await supermanApi.put(`/api/v1/superman/countries/${id}`, {
				name: name.trim(),
				code: code.trim(),
				iso_alpha2: isoAlpha2.trim().toUpperCase(),
				is_active: isActive
			});
			await goto('/superman/countries');
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to save country.';
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!country || !window.confirm(`Delete country "${country.name}"?`)) return;
		deleting = true;
		try {
			await supermanApi.delete(`/api/v1/superman/countries/${id}`);
			await goto('/superman/countries');
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to delete country.';
			deleting = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head>
	<title>Edit Country — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<a href="/superman/countries" class="hover:text-gray-800 dark:hover:text-gray-200">Countries</a>
				<span class="text-gray-400">›</span>
				<a href={`/superman/countries/${id}`} class="hover:text-gray-800 dark:hover:text-gray-200">{country?.name || '…'}</a>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">Edit</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Edit Country</h1>
		</div>

		{#if country}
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
		<div class="py-16 text-center text-xs text-gray-500">Loading country…</div>
	{:else if error && !country}
		<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs text-rose-800">{error}</div>
	{:else if country}
		{#if error}
			<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs font-medium text-rose-800">{error}</div>
		{/if}

		<form
			onsubmit={(e) => {
				e.preventDefault();
				void save();
			}}
			class="space-y-6 rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900"
		>
			<div class="grid grid-cols-1 gap-5 sm:grid-cols-2">
				<div>
					<label for="ce-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="ce-name"
						type="text"
						bind:value={name}
						required
						maxlength="255"
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>

				<div>
					<label for="ce-code" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Country code <span class="text-rose-500">*</span>
					</label>
					<input
						id="ce-code"
						type="text"
						bind:value={code}
						required
						maxlength="8"
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
					<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">Phone country code (digits only).</p>
				</div>

				<div>
					<label for="ce-iso" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">ISO Alpha-2</label>
					<input
						id="ce-iso"
						type="text"
						bind:value={isoAlpha2}
						maxlength="2"
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs uppercase text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>

				<div class="flex flex-col justify-center">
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

			<div class="flex items-center gap-3 border-t border-gray-100 pt-4 dark:border-gray-800">
				<button
					type="submit"
					disabled={saving}
					class="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white shadow-xs transition hover:bg-emerald-700 disabled:opacity-50"
				>
					{saving ? 'Saving…' : 'Save changes'}
				</button>
				<a
					href="/superman/countries"
					class="rounded-lg border border-gray-300 bg-white px-3.5 py-2 text-xs font-semibold text-gray-700 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
				>
					Cancel
				</a>
			</div>
		</form>
	{/if}
</div>
