<script lang="ts">
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';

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

	let submitting = $state(false);
	let error = $state<string | null>(null);
	let flash = $state<string | null>(null);

	async function submit(createAnother = false) {
		error = null;
		flash = null;
		if (!name.trim() || !host.trim()) {
			error = 'Gateway Name and SMTP Host are required.';
			return;
		}
		submitting = true;
		try {
			await supermanApi.post('/api/v1/superman/email-gateways', {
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
			if (createAnother) {
				flash = 'Email gateway created successfully.';
				name = '';
				priority = 1;
				host = '';
				port = 587;
				encryption = 'tls';
				username = '';
				password = '';
				fromAddress = '';
				fromName = '';
				isActive = true;
			} else {
				await goto('/superman/email-gateways');
			}
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to create email gateway.';
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Create Email Gateway — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div>
		<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
			<a href="/superman/email-gateways" class="hover:text-gray-800 dark:hover:text-gray-200">Email Gateways</a>
			<span class="text-gray-400">›</span>
			<span class="font-medium text-gray-700 dark:text-gray-300">Create</span>
		</nav>
		<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">Create Email Gateway</h1>
	</div>

	{#if flash}
		<div class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs font-medium text-emerald-800">{flash}</div>
	{/if}
	{#if error}
		<div class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-medium text-rose-800">{error}</div>
	{/if}

	<form
		onsubmit={(e) => {
			e.preventDefault();
			void submit(false);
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
				<label for="eg-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Gateway Name <span class="text-rose-500">*</span>
				</label>
				<input
					id="eg-name"
					type="text"
					bind:value={name}
					required
					maxlength="255"
					placeholder="e.g., Primary Mailgun SMTP"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
			</div>
			<div>
				<label for="eg-priority" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Priority <span class="text-rose-500">*</span>
				</label>
				<input
					id="eg-priority"
					type="number"
					min="1"
					bind:value={priority}
					required
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
				<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
					Lower number = higher priority (e.g., 1 is tried first, then 2, 3...).
				</p>
			</div>
		</div>

		<div class="grid grid-cols-1 gap-5 md:grid-cols-3">
			<div>
				<label for="eg-host" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					SMTP Host <span class="text-rose-500">*</span>
				</label>
				<input
					id="eg-host"
					type="text"
					bind:value={host}
					required
					maxlength="255"
					placeholder="smtp.mailgun.org"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
			</div>
			<div>
				<label for="eg-port" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					SMTP Port <span class="text-rose-500">*</span>
				</label>
				<input
					id="eg-port"
					type="number"
					min="1"
					max="65535"
					bind:value={port}
					required
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
			</div>
			<div>
				<label for="eg-enc" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Encryption <span class="text-rose-500">*</span>
				</label>
				<select
					id="eg-enc"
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
				<label for="eg-user" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">SMTP Username</label>
				<input
					id="eg-user"
					type="text"
					bind:value={username}
					maxlength="255"
					placeholder="postmaster@yourdomain.com"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
			</div>
			<div>
				<label for="eg-pass" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">SMTP Password</label>
				<div class="mt-1.5 flex items-center rounded-lg border border-gray-300 bg-white focus-within:border-emerald-500 focus-within:ring-1 focus-within:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800">
					<input
						id="eg-pass"
						type={showPassword ? 'text' : 'password'}
						bind:value={password}
						placeholder="Enter SMTP password"
						class="w-full bg-transparent px-3 py-2 text-xs text-gray-900 outline-none dark:text-white"
					/>
					<button
						type="button"
						onclick={() => (showPassword = !showPassword)}
						class="px-2.5 text-[11px] font-semibold text-gray-500 hover:text-gray-800 dark:text-gray-400"
					>
						{showPassword ? 'Hide' : 'Show'}
					</button>
				</div>
			</div>
		</div>

		<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
			<div>
				<label for="eg-from-addr" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					From Email Address
				</label>
				<input
					id="eg-from-addr"
					type="email"
					bind:value={fromAddress}
					placeholder="noreply@yourdomain.com"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
			</div>
			<div>
				<label for="eg-from-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					From Sender Name
				</label>
				<input
					id="eg-from-name"
					type="text"
					bind:value={fromName}
					placeholder="SMS WhiteInfo"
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
			<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
				Only active gateways are used during OTP delivery failover.
			</p>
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
				class="rounded-lg border border-gray-300 bg-white px-3.5 py-2 text-xs font-semibold text-gray-700 shadow-xs hover:bg-gray-50 disabled:opacity-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
			>
				Create & create another
			</button>
			<a
				href="/superman/email-gateways"
				class="rounded-lg px-3.5 py-2 text-xs font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400"
			>
				Cancel
			</a>
		</div>
	</form>
</div>
