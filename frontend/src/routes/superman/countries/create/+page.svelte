<script lang="ts">
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';

	let name = $state('');
	let code = $state('');
	let isoAlpha2 = $state('');
	let isActive = $state(true);

	let submitting = $state(false);
	let error = $state<string | null>(null);
	let flash = $state<string | null>(null);

	async function submit(createAnother = false) {
		error = null;
		flash = null;
		if (!name.trim()) {
			error = 'The name field is required.';
			return;
		}
		if (!code.trim()) {
			error = 'The country code field is required.';
			return;
		}
		submitting = true;
		try {
			await supermanApi.post('/api/v1/superman/countries', {
				name: name.trim(),
				code: code.trim(),
				iso_alpha2: isoAlpha2.trim().toUpperCase(),
				is_active: isActive
			});
			if (createAnother) {
				flash = 'Country created successfully.';
				name = '';
				code = '';
				isoAlpha2 = '';
				isActive = true;
			} else {
				await goto('/superman/countries');
			}
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to create country.';
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Create Country — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div>
		<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
			<a href="/superman/countries" class="hover:text-gray-800 dark:hover:text-gray-200">Countries</a>
			<span class="text-gray-400">›</span>
			<span class="font-medium text-gray-700 dark:text-gray-300">Create</span>
		</nav>
		<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Create Country</h1>
	</div>

	{#if flash}
		<div class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-medium text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-200">
			{flash}
		</div>
	{/if}
	{#if error}
		<div class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-medium text-rose-800 dark:border-rose-800 dark:bg-rose-950/40 dark:text-rose-200">
			{error}
		</div>
	{/if}

	<form
		onsubmit={(e) => {
			e.preventDefault();
			void submit(false);
		}}
		class="space-y-6 rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900"
	>
		<div class="grid grid-cols-1 gap-5 sm:grid-cols-2">
			<div>
				<label for="c-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Name <span class="text-rose-500">*</span>
				</label>
				<input
					id="c-name"
					type="text"
					bind:value={name}
					required
					maxlength="255"
					placeholder="Bangladesh"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
			</div>

			<div>
				<label for="c-code" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Country code <span class="text-rose-500">*</span>
				</label>
				<input
					id="c-code"
					type="text"
					bind:value={code}
					required
					maxlength="8"
					placeholder="880"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
				<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">Phone country code (digits only).</p>
			</div>

			<div>
				<label for="c-iso" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">ISO Alpha-2</label>
				<input
					id="c-iso"
					type="text"
					bind:value={isoAlpha2}
					maxlength="2"
					placeholder="BD"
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

		<div class="flex flex-wrap items-center gap-3 border-t border-gray-100 pt-4 dark:border-gray-800">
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
				class="rounded-lg border border-gray-300 bg-white px-3.5 py-2 text-xs font-semibold text-gray-700 shadow-xs transition hover:bg-gray-50 disabled:opacity-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
			>
				Create & create another
			</button>
			<a
				href="/superman/countries"
				class="rounded-lg px-3.5 py-2 text-xs font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400"
			>
				Cancel
			</a>
		</div>
	</form>
</div>
