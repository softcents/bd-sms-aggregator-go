<script lang="ts">
	/**
	 * One document-level listener that turns every table row in the app into a
	 * link to its record page. Mounted once from the root layout, so new pages
	 * and new tables get the behaviour without per-page wiring.
	 */
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { captureRow, panelFromPath, recordPath, saveRowRecord } from '$lib/row-detail.js';

	// Clicks on controls must keep doing their own job (edit, delete, sort,
	// select, expand, links) instead of opening the record page.
	const INTERACTIVE = [
		'a',
		'button',
		'input',
		'select',
		'textarea',
		'label',
		'summary',
		'option',
		'[contenteditable="true"]',
		'[role="button"]',
		'[role="link"]',
		'[role="checkbox"]',
		'[role="menuitem"]',
		'[role="tab"]',
		'[role="dialog"]',
		'[data-row-ignore]'
	].join(',');

	function onClick(event: MouseEvent) {
		if (event.defaultPrevented || event.button !== 0) return;
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;

		const target = event.target;
		if (!(target instanceof Element)) return;
		if (target.closest(INTERACTIVE)) return;

		const row = target.closest('tbody tr') as HTMLTableRowElement | null;
		if (!row || row.hasAttribute('data-row-ignore')) return;

		const cells = Array.from(row.children).filter((child) => child.tagName === 'TD') as HTMLTableCellElement[];
		if (cells.length === 0) return;
		// Message rows ("No records found", "Loading…") span the whole table.
		if (cells.length === 1 && cells[0].colSpan > 1) return;
		if ((window.getSelection()?.toString() ?? '').trim().length > 0) return;

		const table = row.closest('table');
		const explicit = row.dataset.rowHref ?? table?.dataset.rowHref;
		if (explicit) {
			event.preventDefault();
			event.stopPropagation();
			void goto(explicit);
			return;
		}

		const capture = captureRow(row);
		if (capture.fields.length === 0 && !capture.data) return;

		const record = saveRowRecord({ panel: panelFromPath(window.location.pathname), ...capture });
		event.preventDefault();
		event.stopPropagation();
		void goto(recordPath(record.panel, record.id));
	}

	onMount(() => {
		document.addEventListener('click', onClick, true);
		return () => document.removeEventListener('click', onClick, true);
	});
</script>
