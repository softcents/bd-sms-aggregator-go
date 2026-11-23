const baseURL = import.meta.env.VITE_SP_API_URL ?? '';

const storageKey = 'sms_sp_access_token';
const sessionStorageKey = 'sms_sp_session_token';

export class SpApiError extends Error {
	constructor(
		public status: number,
		public data: Record<string, unknown>
	) {
		super((data.message as string) ?? `HTTP ${status}`);
	}
}

function storedToken(): string | null {
	if (typeof window === 'undefined') {
		return null;
	}

	return localStorage.getItem(storageKey) ?? sessionStorage.getItem(sessionStorageKey);
}

function authorizationHeader(): Record<string, string> {
	const token = storedToken();

	return token ? { Authorization: `Bearer ${token}` } : {};
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
	const response = await fetch(`${baseURL}${path}`, {
		method,
		headers: {
			Accept: 'application/json',
			...authorizationHeader(),
			...(body === undefined ? {} : { 'Content-Type': 'application/json' })
		},
		body: body === undefined ? undefined : JSON.stringify(body)
	});

	if (!response.ok) {
		let data: Record<string, unknown> = {};
		try {
			data = await response.json();
		} catch {
			// A reverse proxy may return a non-JSON error before the API is available.
		}

		throw new SpApiError(response.status, data);
	}

	if (response.status === 204) {
		return undefined as T;
	}

	return response.json() as Promise<T>;
}

function extractSpDispositionFilename(header: string | null, fallback: string): string {
	if (!header) return fallback;
	const match = header.match(/filename\*?=(?:UTF-8'')?"?([^";\r\n]+)"?/i);
	if (match?.[1]) {
		try {
			return decodeURIComponent(match[1].trim());
		} catch {
			return match[1].trim();
		}
	}
	return fallback;
}

export const spApi = {
	get: <T>(path: string) => request<T>('GET', path),
	post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
	put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
	patch: <T>(path: string, body?: unknown) => request<T>('PATCH', path, body),
	delete: <T>(path: string) => request<T>('DELETE', path),
	async fetchBlob(
		path: string,
		signal?: AbortSignal
	): Promise<{ blob: Blob; contentType: string; filename: string }> {
		const response = await fetch(`${baseURL}${path}`, {
			headers: { Accept: '*/*', ...authorizationHeader() },
			signal
		});
		if (!response.ok) {
			let data: Record<string, unknown> = {};
			try {
				data = await response.json();
			} catch {
				// ignore non-JSON failures
			}
			throw new SpApiError(response.status, data);
		}
		const blob = await response.blob();
		const contentType = (response.headers.get('Content-Type') || blob.type || 'application/octet-stream')
			.split(';')[0]
			.trim()
			.toLowerCase();
		const filename = extractSpDispositionFilename(response.headers.get('Content-Disposition'), 'document');
		return { blob, contentType, filename };
	},
	async download(path: string, fallbackFilename: string): Promise<void> {
		const response = await fetch(`${baseURL}${path}`, {
			headers: { Accept: '*/*', ...authorizationHeader() }
		});
		if (!response.ok) {
			let data: Record<string, unknown> = {};
			try {
				data = await response.json();
			} catch {
				// ignore non-JSON failures
			}
			throw new SpApiError(response.status, data);
		}

		const blob = await response.blob();
		const filename = extractSpDispositionFilename(response.headers.get('Content-Disposition'), fallbackFilename);
		const url = URL.createObjectURL(blob);
		const anchor = document.createElement('a');
		anchor.href = url;
		anchor.download = filename;
		document.body.appendChild(anchor);
		anchor.click();
		anchor.remove();
		URL.revokeObjectURL(url);
	},
	getToken(): string | null {
		return storedToken();
	},
	setToken(token: string, remember: boolean = true): void {
		if (typeof window === 'undefined') {
			return;
		}

		this.clearToken();
		if (remember) {
			localStorage.setItem(storageKey, token);
		} else {
			sessionStorage.setItem(sessionStorageKey, token);
		}
	},
	clearToken(): void {
		if (typeof window === 'undefined') {
			return;
		}

		localStorage.removeItem(storageKey);
		sessionStorage.removeItem(sessionStorageKey);
	}
};
