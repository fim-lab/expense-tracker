import { browser } from '$app/environment';
import { page } from '$app/state';
import {
	LANGUAGE_COOKIE,
	isLanguage,
	localeOf,
	parseLanguage,
	type LanguageCode
} from './language';
import { translations, type Translations } from './translations';

/**
 * Set in the browser only: on the server the language comes from the request
 * (page.data.language, read from the cookie by the root layout), so nothing is
 * shared between requests. In the browser it overrides the page data on pages
 * rendered without the cookie (the prerendered login) and right after a switch.
 */
let clientLanguage = $state<LanguageCode | null>(null);

/** The current UI language. Reactive: templates using it rerender on a switch. */
export function language(): LanguageCode {
	if (browser && clientLanguage) return clientLanguage;
	return parseLanguage(page.data?.language);
}

/** The locale for spelled-out dates (month names) in the current language. */
export function locale(): string {
	return localeOf(language());
}

/** The labels in the current language, e.g. `t().nav.dashboard`. */
export function t(): Translations {
	return translations[language()];
}

function readCookie(): LanguageCode | null {
	const match = document.cookie.match(new RegExp(`(?:^|; )${LANGUAGE_COOKIE}=([^;]*)`));
	const value = match ? decodeURIComponent(match[1]) : null;
	return isLanguage(value) ? value : null;
}

/** Picks up the cookie in the browser, for pages the server rendered without it. */
export function initLanguage() {
	const stored = readCookie();
	if (stored) clientLanguage = stored;
	document.documentElement.lang = language();
}

/** Switches the UI language and remembers it in this browser for a year. */
export function setLanguage(code: LanguageCode) {
	document.cookie = `${LANGUAGE_COOKIE}=${code}; path=/; max-age=31536000; SameSite=Lax`;
	clientLanguage = code;
	document.documentElement.lang = code;
}
