<script lang="ts">
	import type { KycZoomDocument } from './KycDocumentPreview.svelte';

	interface Props {
		doc: KycZoomDocument | null;
		onClose: () => void;
	}

	let { doc, onClose }: Props = $props();

	const isPdf = $derived(doc?.mimeType === 'application/pdf');

	function triggerDownload() {
		if (!doc) return;
		const anchor = document.createElement('a');
		anchor.href = doc.url;
		anchor.download = doc.filename || 'document';
		document.body.appendChild(anchor);
		anchor.click();
		anchor.remove();
	}

	function openInNewTab() {
		if (!doc) return;
		window.open(doc.url, '_blank', 'noopener,noreferrer');
	}
</script>

{#if doc}
	<div
		class="fixed inset-0 z-60 flex items-center justify-center bg-gray-950/80 p-4 backdrop-blur-xs"
		onclick={onClose}
		role="button"
		tabindex="-1"
		onkeydown={(e) => e.key === 'Escape' && onClose()}
	>
		<div
			class="relative max-h-[92vh] w-full {isPdf ? 'max-w-5xl' : 'max-w-4xl'} rounded-2xl overflow-hidden bg-white dark:bg-gray-900 shadow-2xl border border-gray-200 dark:border-gray-800 flex flex-col"
			onclick={(e) => e.stopPropagation()}
			onkeydown={(e) => e.stopPropagation()}
			role="dialog"
			tabindex="-1"
			aria-modal="true"
			aria-label={doc.title}
		>
			<div class="flex items-center justify-between gap-3 px-5 py-3 border-b border-gray-100 dark:border-gray-800">
				<div class="min-w-0">
					<h4 class="text-sm font-bold text-gray-900 dark:text-white truncate">{doc.title}</h4>
					{#if doc.filename}
						<p class="text-[11px] font-mono text-gray-400 truncate">{doc.filename}</p>
					{/if}
				</div>
				<div class="flex items-center gap-2 shrink-0">
					<button
						type="button"
						onclick={openInNewTab}
						class="inline-flex items-center gap-1 rounded-lg border border-gray-200 bg-white px-2.5 py-1.5 text-xs font-semibold text-gray-700 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200 cursor-pointer"
					>
						<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" d="M13.5 6H5.25A2.25 2.25 0 0 0 3 8.25v10.5A2.25 2.25 0 0 0 5.25 21h10.5A2.25 2.25 0 0 0 18 18.75V10.5m-10.5 6L21 3m0 0h-5.25M21 3v5.25" />
						</svg>
						Open
					</button>
					<button
						type="button"
						onclick={triggerDownload}
						class="inline-flex items-center gap-1 rounded-lg bg-emerald-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-emerald-700 cursor-pointer"
					>
						<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5M16.5 12 12 16.5m0 0L7.5 12m4.5 4.5V3" />
						</svg>
						Download
					</button>
					<button
						type="button"
						onclick={onClose}
						class="rounded-lg p-1.5 text-xs font-semibold text-gray-500 hover:bg-gray-100 hover:text-gray-800 dark:hover:bg-gray-800 dark:text-gray-400 cursor-pointer"
						aria-label="Close modal"
					>
						✕
					</button>
				</div>
			</div>

			<div class="p-4 flex items-center justify-center bg-gray-50 dark:bg-gray-950/60 overflow-auto">
				{#if isPdf}
					<iframe
						src={doc.url}
						title={doc.title}
						class="h-[78vh] w-full rounded-lg border border-gray-200 dark:border-gray-800 bg-white"
					></iframe>
				{:else}
					<img
						src={doc.url}
						alt={doc.title}
						class="max-h-[78vh] max-w-full object-contain rounded-lg shadow-xs"
					/>
				{/if}
			</div>
		</div>
	</div>
{/if}
