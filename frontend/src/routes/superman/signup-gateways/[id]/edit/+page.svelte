<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';

	interface SignupGatewayDetail {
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
	}

	const id = $derived(page.params.id);

	let gateway = $state<SignupGatewayDetail | null>(null);
	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let error = $state<string | null>(null);

	let name = $state('');
	let priority = $state(1);
	let endpointUrl = $state('');
	let httpMethod = $state('POST');
	let timeoutSeconds = $state(15);
	let bearerToken = $state('');
	let showToken = $state(false);
	let senderId = $state('');
	let phoneFormat = $state('local_bd');
	let bodyTemplate = $state('');
	let isActive = $state(true);

	async function load() {
		loading = true;
		error = null;
		try {
			const res = await supermanApi.get<{ data: SignupGatewayDetail }>(
				`/api/v1/superman/signup-gateways/${id}`
			);
			gateway = res.data;
			name = res.data.name;
			priority = res.data.priority;
			endpointUrl = res.data.endpoint_url;
			httpMethod = res.data.http_method || 'POST';
			timeoutSeconds = res.data.timeout_seconds || 15;
			senderId = res.data.sender_id;
			phoneFormat = res.data.phone_format || 'local_bd';
			bodyTemplate = res.data.body_template;
			isActive = res.data.is_active;
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load signup register gateway.';
		} finally {
			loading = false;
		}
	}

	async function save() {
		error = null;
		if (!name.trim() || !endpointUrl.trim() || !senderId.trim()) {
			error = 'Gateway Name, Endpoint URL, and Sender ID are required.';
			return;
		}
		saving = true;
		try {
			await supermanApi.put(`/api/v1/superman/signup-gateways/${id}`, {
				name: name.trim(),
				priority: Number(priority) || 1,
				endpoint_url: endpointUrl.trim(),
				http_method: httpMethod,
				timeout_seconds: Number(timeoutSeconds) || 15,
				bearer_token: bearerToken.trim(),
				sender_id: senderId.trim(),
				phone_format: phoneFormat,
				body_template: bodyTemplate.trim(),
				is_active: isActive
			});
			await goto('/superman/signup-gateways');
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to update signup register gateway.';
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!gateway || !window.confirm(`Delete signup register gateway "${gateway.name}"?`)) return;
		deleting = true;
		try {
			await supermanApi.delete(`/api/v1/superman/signup-gateways/${id}`);
			await goto('/superman/signup-gateways');
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to delete signup register gateway.';
			deleting = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head>
	<title>Edit Signup Register Gateway — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<a href="/superman/signup-gateways" class="hover:text-gray-800 dark:hover:text-gray-200">
					Signup Register Gateways
				</a>
				<span class="text-gray-400">›</span>
				<a href={`/superman/signup-gateways/${id}`} class="hover:text-gray-800 dark:hover:text-gray-200">
					{gateway?.name || '…'}
				</a>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">Edit</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">
				Edit Signup Register Gateway
			</h1>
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
		<div class="py-16 text-center text-xs text-gray-500">Loading signup register gateway…</div>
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
				<h2 class="text-base font-bold text-gray-950 dark:text-white">HTTP API Configuration</h2>
				<p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
					Same payload as POST /api/v1/messages: bearer token, sender_id, numbers, and body.
				</p>
			</div>

			<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
				<div>
					<label for="sge-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Gateway Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="sge-name"
						type="text"
						bind:value={name}
						required
						maxlength="255"
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
				<div>
					<label for="sge-priority" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Priority <span class="text-rose-500">*</span>
					</label>
					<input
						id="sge-priority"
						type="number"
						min="1"
						bind:value={priority}
						required
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
			</div>

			<div>
				<label for="sge-url" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Endpoint URL <span class="text-rose-500">*</span>
				</label>
				<input
					id="sge-url"
					type="url"
					bind:value={endpointUrl}
					required
					maxlength="2048"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
			</div>

			<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
				<div>
					<label for="sge-method" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						HTTP Method <span class="text-rose-500">*</span>
					</label>
					<select
						id="sge-method"
						bind:value={httpMethod}
						required
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					>
						<option value="POST">POST (JSON body)</option>
						<option value="GET">GET (query string)</option>
					</select>
				</div>
				<div>
					<label for="sge-timeout" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Timeout (seconds) <span class="text-rose-500">*</span>
					</label>
					<input
						id="sge-timeout"
						type="number"
						min="1"
						max="60"
						bind:value={timeoutSeconds}
						required
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
			</div>

			<div>
				<label for="sge-token" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Bearer Access Token
				</label>
				<div class="mt-1.5 flex items-center rounded-lg border border-gray-300 bg-white focus-within:border-emerald-500 focus-within:ring-1 focus-within:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800">
					<input
						id="sge-token"
						type={showToken ? 'text' : 'password'}
						bind:value={bearerToken}
						placeholder={gateway.has_bearer_token ? 'Leave blank to keep existing bearer token' : 'Paste bearer access token'}
						class="w-full bg-transparent px-3 py-2 text-xs text-gray-900 outline-none dark:text-white"
					/>
					<button
						type="button"
						onclick={() => (showToken = !showToken)}
						class="px-2.5 text-[11px] font-semibold text-gray-500 hover:text-gray-800"
					>
						{showToken ? 'Hide' : 'Show'}
					</button>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
				<div>
					<label for="sge-sender" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Sender ID (label) <span class="text-rose-500">*</span>
					</label>
					<input
						id="sge-sender"
						type="text"
						bind:value={senderId}
						required
						maxlength="255"
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					/>
				</div>
				<div>
					<label for="sge-phone-fmt" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
						Phone Format <span class="text-rose-500">*</span>
					</label>
					<select
						id="sge-phone-fmt"
						bind:value={phoneFormat}
						required
						class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
					>
						<option value="local_bd">Local BD (017XXXXXXXX)</option>
						<option value="e164">E.164 (+8801XXXXXXXXX)</option>
					</select>
				</div>
			</div>

			<div>
				<label for="sge-tpl" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					OTP Message Template <span class="text-rose-500">*</span>
				</label>
				<textarea
					id="sge-tpl"
					rows="3"
					bind:value={bodyTemplate}
					required
					maxlength="1000"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white p-3 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				></textarea>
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
					href="/superman/signup-gateways"
					class="rounded-lg border border-gray-300 bg-white px-3.5 py-2 text-xs font-semibold text-gray-700 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
				>
					Cancel
				</a>
			</div>
		</form>
	{/if}
</div>
