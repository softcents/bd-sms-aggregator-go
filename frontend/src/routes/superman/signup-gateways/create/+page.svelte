<script lang="ts">
	import { goto } from '$app/navigation';
	import { supermanApi } from '$lib/superman-api.js';

	const defaultTemplate = 'Your SMS WhiteInfo verification code is: {otp}. Valid for {minutes} minutes.';

	let name = $state('');
	let priority = $state(1);
	let endpointUrl = $state('');
	let httpMethod = $state('POST');
	let timeoutSeconds = $state(15);
	let bearerToken = $state('');
	let showToken = $state(false);
	let senderId = $state('');
	let phoneFormat = $state('local_bd');
	let bodyTemplate = $state(defaultTemplate);
	let isActive = $state(true);

	let submitting = $state(false);
	let error = $state<string | null>(null);
	let flash = $state<string | null>(null);

	async function submit(createAnother = false) {
		error = null;
		flash = null;
		if (!name.trim() || !endpointUrl.trim() || !bearerToken.trim() || !senderId.trim()) {
			error = 'Gateway Name, Endpoint URL, Bearer Access Token, and Sender ID are required.';
			return;
		}
		submitting = true;
		try {
			await supermanApi.post('/api/v1/superman/signup-gateways', {
				name: name.trim(),
				priority: Number(priority) || 1,
				endpoint_url: endpointUrl.trim(),
				http_method: httpMethod,
				timeout_seconds: Number(timeoutSeconds) || 15,
				bearer_token: bearerToken.trim(),
				sender_id: senderId.trim(),
				phone_format: phoneFormat,
				body_template: bodyTemplate.trim() || defaultTemplate,
				is_active: isActive
			});
			if (createAnother) {
				flash = 'Signup register gateway created successfully.';
				name = '';
				priority = 1;
				endpointUrl = '';
				httpMethod = 'POST';
				timeoutSeconds = 15;
				bearerToken = '';
				senderId = '';
				phoneFormat = 'local_bd';
				bodyTemplate = defaultTemplate;
				isActive = true;
			} else {
				await goto('/superman/signup-gateways');
			}
		} catch (err: unknown) {
			error = err instanceof Error ? err.message : 'Unable to create signup register gateway.';
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Create Signup Register Gateway — Superman Administrator</title>
</svelte:head>

<div class="mx-auto max-w-4xl space-y-5">
	<div>
		<nav class="flex items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
			<a href="/superman/signup-gateways" class="hover:text-gray-800 dark:hover:text-gray-200">
				Signup Register Gateways
			</a>
			<span class="text-gray-400">›</span>
			<span class="font-medium text-gray-700 dark:text-gray-300">Create</span>
		</nav>
		<h1 class="mt-1 text-2xl font-bold tracking-tight text-gray-950 dark:text-white">
			Create Signup Register Gateway
		</h1>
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
			<h2 class="text-base font-bold text-gray-950 dark:text-white">HTTP API Configuration</h2>
			<p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
				Same payload as POST /api/v1/messages: bearer token, sender_id, numbers, and body. Used for register-page phone OTPs with priority failover.
			</p>
		</div>

		<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
			<div>
				<label for="sg-name" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Gateway Name <span class="text-rose-500">*</span>
				</label>
				<input
					id="sg-name"
					type="text"
					bind:value={name}
					required
					maxlength="255"
					placeholder="e.g., Production WhiteInfo API"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
			</div>
			<div>
				<label for="sg-priority" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Priority <span class="text-rose-500">*</span>
				</label>
				<input
					id="sg-priority"
					type="number"
					min="1"
					bind:value={priority}
					required
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
				<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
					Lower number = higher priority (1 is tried first, then 2, 3…).
				</p>
			</div>
		</div>

		<div>
			<label for="sg-url" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
				Endpoint URL <span class="text-rose-500">*</span>
			</label>
			<input
				id="sg-url"
				type="url"
				bind:value={endpointUrl}
				required
				maxlength="2048"
				placeholder="https://sms.whiteinfobd.com/api/v1/messages"
				class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
			/>
		</div>

		<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
			<div>
				<label for="sg-method" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					HTTP Method <span class="text-rose-500">*</span>
				</label>
				<select
					id="sg-method"
					bind:value={httpMethod}
					required
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				>
					<option value="POST">POST (JSON body)</option>
					<option value="GET">GET (query string)</option>
				</select>
			</div>
			<div>
				<label for="sg-timeout" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Timeout (seconds) <span class="text-rose-500">*</span>
				</label>
				<input
					id="sg-timeout"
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
			<label for="sg-token" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
				Bearer Access Token <span class="text-rose-500">*</span>
			</label>
			<div class="mt-1.5 flex items-center rounded-lg border border-gray-300 bg-white focus-within:border-emerald-500 focus-within:ring-1 focus-within:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800">
				<input
					id="sg-token"
					type={showToken ? 'text' : 'password'}
					bind:value={bearerToken}
					required
					placeholder="Paste bearer access token"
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
			<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
				Create this from a customer account: Developer → Access Tokens. Shown only when you type a new value.
			</p>
		</div>

		<div class="grid grid-cols-1 gap-5 md:grid-cols-2">
			<div>
				<label for="sg-sender" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Sender ID (label) <span class="text-rose-500">*</span>
				</label>
				<input
					id="sg-sender"
					type="text"
					bind:value={senderId}
					required
					maxlength="255"
					placeholder="8809639228866"
					class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
				/>
				<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
					The sender label from GET /api/v1/senders, not the numeric database id.
				</p>
			</div>
			<div>
				<label for="sg-phone-fmt" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
					Phone Format <span class="text-rose-500">*</span>
				</label>
				<select
					id="sg-phone-fmt"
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
			<label for="sg-tpl" class="block text-xs font-semibold text-gray-800 dark:text-gray-200">
				OTP Message Template <span class="text-rose-500">*</span>
			</label>
			<textarea
				id="sg-tpl"
				rows="3"
				bind:value={bodyTemplate}
				required
				maxlength="1000"
				class="mt-1.5 w-full rounded-lg border border-gray-300 bg-white p-3 text-xs text-gray-900 outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
			></textarea>
			<p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
				Use &#123;otp&#125; for the code and &#123;minutes&#125; for expiry.
			</p>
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
				Only active gateways are used during register OTP failover.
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
				href="/superman/signup-gateways"
				class="rounded-lg px-3.5 py-2 text-xs font-semibold text-gray-600 hover:text-gray-900 dark:text-gray-400"
			>
				Cancel
			</a>
		</div>
	</form>
</div>
