import { browser } from '$app/environment';

/** Languages the UI can be shown in; only English so far. */
export const LANGUAGES = [{ code: 'en', label: 'English' }] as const;

export type LanguageCode = (typeof LANGUAGES)[number]['code'];

const STORAGE_KEY = 'language';

/** The language picked in this browser, English when none (or an unknown one) is stored. */
export function storedLanguage(): LanguageCode {
	if (!browser) return 'en';
	const stored = localStorage.getItem(STORAGE_KEY);
	return LANGUAGES.find((l) => l.code === stored)?.code ?? 'en';
}

/** Remembers the language in this browser only; it is not sent to the server. */
export function storeLanguage(code: LanguageCode) {
	localStorage.setItem(STORAGE_KEY, code);
	document.documentElement.lang = code;
}
