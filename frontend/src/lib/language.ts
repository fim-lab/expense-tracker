/** Languages the UI can be shown in. */
export const LANGUAGES = [
	{ code: 'en', label: 'English' },
	{ code: 'de', label: 'Deutsch' }
] as const;

export type LanguageCode = (typeof LANGUAGES)[number]['code'];

export const DEFAULT_LANGUAGE: LanguageCode = 'en';

/**
 * The cookie holding the language. A cookie rather than localStorage, so the
 * server renders the page in the right language and nothing flickers on load.
 * It is set in the browser only; the API never reads it.
 */
export const LANGUAGE_COOKIE = 'language';

export function isLanguage(value: unknown): value is LanguageCode {
	return LANGUAGES.some((l) => l.code === value);
}

/** The language, or the default for a missing or unknown one. */
export function parseLanguage(value: unknown): LanguageCode {
	return isLanguage(value) ? value : DEFAULT_LANGUAGE;
}

/** The locale for dates and numbers that are spelled out (month names). */
export function localeOf(code: LanguageCode): string {
	return code === 'de' ? 'de-DE' : 'en-GB';
}
