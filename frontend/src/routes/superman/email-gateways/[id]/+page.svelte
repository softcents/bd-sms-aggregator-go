<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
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
		created_at: string;
		updated_at: string;
	}

	const id = $derived(page.params.id);

	let gateway = $state<EmailGatewayDetail | null>(null);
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
			const res = await supermanApi.get<{ data: EmailGatewayDetail }>(
				`/api/v1/superman/email-gateways/${id}`
			);
			gateway = res.data;
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to load email gateway.';
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head>
	<title>View Email Gateway — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<div>
			<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
				<a href="/superman/email-gateways" class="hover:text-gray-800 dark:hover:text-gray-200">Email Gateways</a>
				<span class="text-gray-400">›</span>
				<span>{gateway?.name || '…'}</span>
				<span class="text-gray-400">›</span>
				<span class="font-medium text-gray-700 dark:text-gray-300">View</span>
			</nav>
			<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">View Email Gateway</h1>
		</div>

		{#if gateway}
			<a
				href={`/superman/email-gateways/${gateway.id}/edit`}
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
		<div class="py-16 text-center text-xs text-gray-500">Loading email gateway…</div>
	{:else if error}
		<div class="rounded-xl border border-rose-200 bg-rose-50 p-4 text-xs font-medium text-rose-800">{error}</div>
	{:else if gateway}
		<div class="rounded-2xl border border-gray-200 bg-white p-6 shadow-xs dark:border-gray-800 dark:bg-gray-900">
			<h2 class="border-b border-gray-100 pb-3 text-base font-bold text-gray-950 dark:border-gray-800 dark:text-white">
				SMTP Server Configuration
			</h2>

			<div class="mt-5 grid grid-cols-1 gap-6 sm:grid-cols-2">
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Gateway Name</span>
					<span class="mt-1 block text-sm font-bold text-gray-950 dark:text-white">{gateway.name}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Priority</span>
					<span class="mt-1 inline-flex rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-xs font-semibold text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-300">
						Priority {gateway.priority}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">SMTP Host</span>
					<span class="mt-1 block font-mono text-xs text-gray-900 dark:text-gray-100">{gateway.host}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">SMTP Port</span>
					<span class="mt-1 block font-mono text-xs text-gray-900 dark:text-gray-100">{gateway.port}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Encryption</span>
					<span class="mt-1 inline-flex rounded-md border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-xs font-semibold uppercase text-emerald-700">
						{gateway.encryption || 'none'}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">Status</span>
					<span class="mt-1 block text-xs font-semibold {gateway.is_active ? 'text-emerald-600' : 'text-rose-600'}">
						{gateway.is_active ? 'Active' : 'Inactive'}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">SMTP Username</span>
					<span class="mt-1 block text-xs text-gray-900 dark:text-gray-100">{gateway.username || '—'}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">SMTP Password</span>
					<span class="mt-1 block text-xs text-gray-700 dark:text-gray-300">
						{gateway.has_password ? '•••••••• (Configured)' : 'Not set'}
					</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">From Email Address</span>
					<span class="mt-1 block text-xs text-gray-900 dark:text-gray-100">{gateway.from_address || '—'}</span>
				</div>
				<div>
					<span class="block text-xs font-medium text-gray-500 dark:text-gray-400">From Sender Name</span>
					<span class="mt-1 block text-xs text-gray-900 dark:text-gray-100">{gateway.from_name || '—'}</span>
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
			<a href="/superman/email-gateways" class="text-xs font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400">
				← Back to Email Gateways
			</a>
		</div>
	{/if}
</div>
