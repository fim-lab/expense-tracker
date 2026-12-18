import type { Handle } from '@sveltejs/kit';
import { LANGUAGE_COOKIE, parseLanguage } from '$lib/language';

/** Renders <html lang> in the language picked in the settings (a cookie). */
export const handle: Handle = async ({ event, resolve }) => {
	const language = parseLanguage(event.cookies.get(LANGUAGE_COOKIE));
	return resolve(event, {
		transformPageChunk: ({ html }) => html.replace('<html lang="en">', `<html lang="${language}">`)
	});
};
