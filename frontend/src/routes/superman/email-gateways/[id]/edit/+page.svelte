<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';

	interface EmailGatewayDetail {
		id: number;
		name: string;
		host: string;
		port: number;
		username: string;
		has_password: boolean;
		encryption: string;
		from_address: string;
		from_name: string;
		priority: number;
		is_active: boolean;
	}

	const id = $derived(page.params.id);

	let gateway = $state<EmailGatewayDetail | null>(null);
	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let error = $state<string | null>(null);

	let name = $state('');
	let priority = $state(1);
	let host = $state('');
	let port = $state(587);
	let encryption = $state('tls');
	let username = $state('');
	let password = $state('');
	let showPassword = $state(false);
	let fromAddress = $state('');
	let fromName = $state('');
	let isActive = $state(true);

	async function load() {
		loading = true;
		error = null;
		try {
			const res = await supermanApi.get<{ data: EmailGatewayDetail }>(
				`/api/v1/superman/email-gateways/${id}`
			);
			gateway = res.data;
			name = res.data.name;
			priority = res.data.priority;
			host = res.data.host;
			port = res.data.port;
			encryption = res.data.encryption || 'tls';
			username = res.data.username || '';
			fromAddress = res.data.from_address || '';
			fromName = res.data.from_name || '';
			isActive = res.data.is_active;
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load email gateway.';
		} finally {
			loading = false;
		}
	}

	async function save() {
		error = null;
		if (!name.trim() || !host.trim()) {
			error = 'Gateway Name and SMTP Host are required.';
			return;
		}
		saving = true;
		try {
			await supermanApi.put(`/api/v1/superman/email-gateways/${id}`, {
				name: name.trim(),
				priority: Number(priority) || 1,
				host: host.trim(),
				port: Number(port) || 587,
				encryption,
				username: username.trim(),
				password,
				from_address: fromAddress.trim(),
				from_name: fromName.trim(),
				is_active: isActive
			});
			await goto('/superman/email-gateways');
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to update email gateway.';
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!gateway || !window.confirm(`Delete email gateway "${gateway.name}"?`)) return;
		deleting = true;
		try {
			await supermanApi.delete(`/api/v1/superman/email-gateways/${id}`);
			await goto('/superman/email-gateways');
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to delete email gateway.';
			deleting = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head>
	<title>Edit Email Gateway — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<a href="/superman/email-gateways" class="hover:text-gray-800 dark:hover:text-gray-200">Email Gateways</a>
				<span class="text-gray-400">›</span>
				<a href={`/superman/email-gateways/${id}`} class="hover:text-gray-800 dark:hover:text-gray-200">{gateway?.name || '…'}</a>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">Edit</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Edit Email Gateway</h1>
		</div>

		{#if gateway}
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
		<div class="py-16 text-center text-xs text-gray-500">Loading email gateway…</div>
	{:else if error && !gateway}
		<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs text-rose-800">{error}</div>
	{:else if gateway}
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
			<div class="border-b border-gray-100 pb-4 dark:border-gray-800">
				<h2 class="text-base font-bold text-gray-950 dark:text-white">SMTP Server Configuration</h2>
				<p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
					Configure SMTP gateway details, credentials, and priority order.
				</p>
			</div>

			<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
				<div>
					<label for="ege-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Gateway Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="ege-name"
						type="text"
						bind:value={name}
						required
						maxlength="255"
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
				<div>
					<label for="ege-priority" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Priority <span class="text-rose-500">*</span>
					</label>
					<input
						id="ege-priority"
						type="number"
						min="1"
						bind:value={priority}
						required
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-5 md:grid-cols-3">
				<div>
					<label for="ege-host" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						SMTP Host <span class="text-rose-500">*</span>
					</label>
					<input
						id="ege-host"
						type="text"
						bind:value={host}
						required
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
				<div>
					<label for="ege-port" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						SMTP Port <span class="text-rose-500">*</span>
					</label>
					<input
						id="ege-port"
						type="number"
						min="1"
						max="65535"
						bind:value={port}
						required
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
				<div>
					<label for="ege-enc" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Encryption <span class="text-rose-500">*</span>
					</label>
					<select
						id="ege-enc"
						bind:value={encryption}
						required
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					>
						<option value="tls">TLS</option>
						<option value="ssl">SSL</option>
						<option value="none">None / Plain</option>
					</select>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
				<div>
					<label for="ege-user" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">SMTP Username</label>
					<input
						id="ege-user"
						type="text"
						bind:value={username}
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
				<div>
					<label for="ege-pass" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">SMTP Password</label>
					<div class="mt-1.5 flex items-center rounded-lg border border-gray-300 bg-white focus-within:border-emerald-500 focus-within:ring-1 focus-within:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800">
						<input
							id="ege-pass"
							type={showPassword ? 'text' : 'password'}
							bind:value={password}
							placeholder={gateway.has_password ? 'Leave blank to keep existing password' : 'Enter SMTP password'}
							class="w-full bg-transparent px-3 py-2 text-xs text-gray-900 outline-none dark:text-white"
						/>
						<button
							type="button"
							onclick={() => (showPassword = !showPassword)}
							class="px-2.5 text-[11px] font-semibold text-gray-500 hover:text-gray-800"
						>
							{showPassword ? 'Hide' : 'Show'}
						</button>
					</div>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
				<div>
					<label for="ege-from-addr" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">From Email Address</label>
					<input
						id="ege-from-addr"
						type="email"
						bind:value={fromAddress}
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
				<div>
					<label for="ege-from-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">From Sender Name</label>
					<input
						id="ege-from-name"
						type="text"
						bind:value={fromName}
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
			</div>

			<div>
				<label class="inline-flex cursor-pointer items-center gap-2.5">
					<input
						type="checkbox"
						bind:checked={isActive}
						class="h-4 w-4 rounded border-gray-300 text-emerald-600 focus:ring-emerald-500"
					/>
					<span class="text-xs font-semibold text-gray-800 dark:text-gray-200">Active Gateway</span>
				</label>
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
					href="/superman/email-gateways"
					class="rounded-lg border border-gray-300 bg-white px-3.5 py-2 text-xs font-semibold text-gray-700 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
				>
					Cancel
				</a>
			</div>
		</form>
	{/if}
</div>
