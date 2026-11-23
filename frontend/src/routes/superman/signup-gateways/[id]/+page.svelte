<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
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
		created_at: string;
		updated_at: string;
	}

	const id = $derived(page.params.id);

	let gateway = $state<SignupGatewayDetail | null>(null);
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
			const res = await supermanApi.get<{ data: SignupGatewayDetail }>(
				`/api/v1/superman/signup-gateways/${id}`
			);
			gateway = res.data;
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load signup register gateway.';
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head>
	<title>View Signup Register Gateway — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<a href="/superman/signup-gateways" class="hover:text-gray-800 dark:hover:text-gray-200">
					Signup Register Gateways
				</a>
				<span class="text-gray-400">›</span>
				<span>{gateway?.name || '…'}</span>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">View</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">
				View Signup Register Gateway
			</h1>
		</div>

		{#if gateway}
			<a
				href={`/superman/signup-gateways/${gateway.id}/edit`}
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
		<div class="py-16 text-center text-xs text-gray-500">Loading signup register gateway…</div>
	{:else if error}
		<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs font-medium text-rose-800">{error}</div>
	{:else if gateway}
		<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
			<h2 class="border-b border-gray-100 pb-3 text-base font-bold text-gray-950 dark:border-gray-800 dark:text-white">
				HTTP API Configuration
			</h2>

			<div class="mt-5 grid grid-cols-1 gap-6 sm:grid-cols-2">
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Gateway Name</span>
					<span class="mt-1 block text-sm font-bold text-gray-950 dark:text-white">{gateway.name}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Priority</span>
					<span class="mt-1 inline-flex rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700">
						Priority {gateway.priority}
					</span>
				</div>
				<div class="sm:col-span-2">
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Endpoint URL</span>
					<span class="mt-1 block break-all font-mono text-xs text-gray-900 dark:text-gray-100">
						{gateway.endpoint_url}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">HTTP Method</span>
					<span class="mt-1 inline-flex rounded-md border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-xs font-semibold text-emerald-700">
						{gateway.http_method}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Timeout</span>
					<span class="mt-1 block text-xs text-gray-900 dark:text-gray-100">{gateway.timeout_seconds} seconds</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Sender ID</span>
					<span class="mt-1 block font-mono text-xs font-semibold text-gray-900 dark:text-gray-100">{gateway.sender_id}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Phone Format</span>
					<span class="mt-1 block text-xs text-gray-900 dark:text-gray-100">
						{gateway.phone_format === 'e164' ? 'E.164 (+8801XXXXXXXXX)' : 'Local BD (017XXXXXXXX)'}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Bearer Access Token</span>
					<span class="mt-1 block text-xs text-gray-700 dark:text-gray-300">
						{gateway.has_bearer_token ? '•••••••• (Configured)' : 'Not set'}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Status</span>
					<span class="mt-1 block text-xs font-semibold {gateway.is_active ? 'text-emerald-600' : 'text-rose-600'}">
						{gateway.is_active ? 'Active' : 'Inactive'}
					</span>
				</div>
				<div class="sm:col-span-2">
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">OTP Message Template</span>
					<div class="mt-1.5 whitespace-pre-wrap rounded-xl border border-gray-200 bg-gray-50/70 p-3.5 font-mono text-xs text-gray-900 dark:border-gray-800 dark:bg-gray-800/60 dark:text-gray-100">
						{gateway.body_template}
					</div>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Created At</span>
					<span class="mt-1 block text-xs text-gray-700 dark:text-gray-300">{fmtDate(gateway.created_at)}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Last Updated</span>
					<span class="mt-1 block text-xs text-gray-700 dark:text-gray-300">{fmtDate(gateway.updated_at)}</span>
				</div>
			</div>
		</div>

		<div>
			<a href="/superman/signup-gateways" class="text-xs font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400">
				← Back to Signup Register Gateways
			</a>
		</div>
	{/if}
</div>
