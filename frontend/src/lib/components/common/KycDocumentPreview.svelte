<script module lang="ts">
	export interface KycZoomDocument {
		url: string;
		title: string;
		mimeType: string;
		filename: string;
	}
</script>

<script lang="ts">
	import { supermanApi } from '$lib/superman-api.js';
	import { spApi } from '$lib/sp-api.js';

	interface Props {
		endpoint: string;
		hasDocument: boolean;
		title: string;
		apiClient?: 'superman' | 'sp';
		emptyText?: string;
		rawValue?: string | null;
		heightClass?: string;
		onZoom?: (doc: KycZoomDocument) => void;
	}

	let {
		endpoint,
		hasDocument,
		title,
		apiClient = 'superman',
		emptyText = 'No document uploaded',
		rawValue = null,
		heightClass = 'h-52',
		onZoom
	}: Props = $props();

	let loading = $state(false);
	let errorMessage = $state<string | null>(null);
	let objectUrl = $state<string | null>(null);
	let mimeType = $state<string>('');
	let filename = $state<string>('');
	let reloadSeq = $state(0);

	const isPdf = $derived(mimeType === 'application/pdf');
	const isImage = $derived(mimeType.startsWith('image/'));

	function defaultFilename(): string {
		if (rawValue && !rawValue.startsWith('data:')) {
			const clean = rawValue.split(/[\\/]/).pop();
			if (clean) return clean;
		}
		const slug = title.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_|_$/g, '');
		const ext = isPdf ? '.pdf' : '.jpg';
		return `${slug || 'kyc_document'}${ext}`;
	}

	$effect(() => {
		const shouldLoad = hasDocument && Boolean(endpoint);
		const _seq = reloadSeq;
		void _seq;

		let active = true;
		let createdUrl: string | null = null;
		const controller = new AbortController();

		objectUrl = null;
		mimeType = '';
		filename = '';
		errorMessage = null;

		if (!shouldLoad) {
			loading = false;
			return () => {
				active = false;
				controller.abort();
			};
		}

		loading = true;
		const client = apiClient === 'sp' ? spApi : supermanApi;

		client
			.fetchBlob(endpoint, controller.signal)
			.then((res) => {
				if (!active) return;
				createdUrl = URL.createObjectURL(res.blob);
				objectUrl = createdUrl;
				mimeType = res.contentType;
				filename = res.filename && res.filename !== 'document' ? res.filename : defaultFilename();
			})
			.catch((err: unknown) => {
				if (!active || controller.signal.aborted) return;
				const status = (err as { status?: number })?.status;
				if (status === 404) {
					errorMessage = 'Document file not found on storage';
				} else if (status === 401 || status === 403) {
					errorMessage = 'Access denied to document';
				} else {
					errorMessage = err instanceof Error ? err.message : 'Unable to load preview';
				}
			})
			.finally(() => {
				if (active) {
					loading = false;
				}
			});

		return () => {
			active = false;
			controller.abort();
			if (createdUrl) {
				URL.revokeObjectURL(createdUrl);
			}
		};
	});

	function triggerZoom() {
		if (!objectUrl || !onZoom) return;
		onZoom({
			url: objectUrl,
			title,
			mimeType,
			filename: filename || defaultFilename()
		});
	}

	async function triggerDownload() {
		const targetFilename = filename || defaultFilename();
		if (objectUrl) {
			const anchor = document.createElement('a');
			anchor.href = objectUrl;
			anchor.download = targetFilename;
			document.body.appendChild(anchor);
			anchor.click();
			anchor.remove();
			return;
		}
		const client = apiClient === 'sp' ? spApi : supermanApi;
		const sep = endpoint.includes('?') ? '&' : '?';
		try {
			await client.download(`${endpoint}${sep}download=1`, targetFilename);
		} catch (err: unknown) {
			errorMessage = err instanceof Error ? err.message : 'Download failed';
		}
	}

	function openInNewTab() {
		if (!objectUrl) return;
		window.open(objectUrl, '_blank', 'noopener,noreferrer');
	}
</script>

<div class="space-y-2">
	<div class="flex items-center justify-between gap-2">
		<span class="text-xs font-semibold text-gray-700 dark:text-gray-300 truncate">{title}</span>
		{#if hasDocument}
			<div class="flex items-center gap-2 shrink-0">
				{#if objectUrl && onZoom}
					<button
						type="button"
						onclick={triggerZoom}
						class="inline-flex items-center gap-1 text-[11px] font-semibold text-emerald-600 hover:text-emerald-700 hover:underline dark:text-emerald-400 cursor-pointer"
						title="Zoom preview"
					>
						<span>{isPdf ? 'Expand' : 'Zoom'}</span>
						<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" d="m21 21-5.197-5.197m0 0A7.5 7.5 0 1 0 5.196 5.196a7.5 7.5 0 0 0 10.607 10.607ZM10.5 7.5v6m3-3h-6" />
						</svg>
					</button>
				{/if}
				{#if objectUrl && isPdf}
					<button
						type="button"
						onclick={openInNewTab}
						class="inline-flex items-center gap-1 text-[11px] font-semibold text-sky-600 hover:text-sky-700 hover:underline dark:text-sky-400 cursor-pointer"
						title="Open PDF in new tab"
					>
						<span>Open</span>
						<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" d="M13.5 6H5.25A2.25 2.25 0 0 0 3 8.25v10.5A2.25 2.25 0 0 0 5.25 21h10.5A2.25 2.25 0 0 0 18 18.75V10.5m-10.5 6L21 3m0 0h-5.25M21 3v5.25" />
						</svg>
					</button>
				{/if}
				{#if objectUrl}
					<button
						type="button"
						onclick={triggerDownload}
						class="inline-flex items-center gap-1 rounded bg-emerald-50 px-2 py-0.5 text-[11px] font-semibold text-emerald-700 hover:bg-emerald-100 dark:bg-emerald-950/50 dark:text-emerald-300 dark:hover:bg-emerald-950 cursor-pointer transition"
						title="Download document"
					>
						<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5M16.5 12 12 16.5m0 0L7.5 12m4.5 4.5V3" />
						</svg>
						<span>Download</span>
					</button>
				{/if}
			</div>
		{/if}
	</div>

	<div class="{heightClass} rounded-xl border border-gray-200 bg-gray-50 dark:border-gray-700 dark:bg-gray-800/70 flex items-center justify-center p-2 overflow-hidden shadow-2xs relative">
		{#if !hasDocument}
			<span class="text-xs text-gray-400 italic">{emptyText}</span>
		{:else if loading}
			<div class="flex flex-col items-center gap-2 text-gray-400">
				<div class="h-6 w-6 animate-spin rounded-full border-2 border-emerald-600 border-t-transparent"></div>
				<span class="text-[11px]">Loading preview…</span>
			</div>
		{:else if errorMessage}
			<div class="flex flex-col items-center gap-2 px-4 text-center">
				<svg class="h-7 w-7 text-rose-400" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z" />
				</svg>
				<span class="text-xs font-medium text-rose-600 dark:text-rose-400">{errorMessage}</span>
				<button
					type="button"
					onclick={() => (reloadSeq += 1)}
					class="rounded-md border border-gray-300 bg-white px-2.5 py-1 text-[11px] font-semibold text-gray-700 hover:bg-gray-50 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200 cursor-pointer"
				>
					Retry
				</button>
			</div>
		{:else if objectUrl && isImage}
			<button
				type="button"
				onclick={triggerZoom}
				class="flex h-full w-full items-center justify-center cursor-zoom-in focus:outline-none"
				title="Click to zoom {title}"
			>
				<img
					src={objectUrl}
					alt={title}
					class="max-h-full max-w-full object-contain rounded-lg transition-transform hover:scale-[1.01]"
				/>
			</button>
		{:else if objectUrl && isPdf}
			<div class="relative h-full w-full">
				<iframe
					src="{objectUrl}#toolbar=0&navpanes=0"
					title={title}
					class="h-full w-full rounded-lg border-0 bg-white"
				></iframe>
				<span class="pointer-events-none absolute top-1.5 left-1.5 rounded bg-gray-900/75 px-1.5 py-0.5 text-[10px] font-bold uppercase tracking-wider text-white">
					PDF
				</span>
			</div>
		{:else if objectUrl}
			<div class="flex flex-col items-center gap-2 text-center px-3">
				<span class="text-xs font-semibold text-gray-700 dark:text-gray-200">{filename || title}</span>
				<button
					type="button"
					onclick={triggerDownload}
					class="rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-700 cursor-pointer"
				>
					Download File
				</button>
			</div>
		{/if}
	</div>
</div>
