import { building } from '$app/environment';
import { env } from '$env/dynamic/private';
import { DEFAULT_LANGUAGE, LANGUAGE_COOKIE, parseLanguage } from '$lib/language';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ cookies }) => {
	return {
		// The import is a migration aid, offered in the settings dialog only where
		// it is switched on. Prerendered pages (the login) cannot read the runtime env.
		showImport: !building && env.SHOW_IMPORT_SETTING === 'true',
		// Read by $lib/i18n.svelte.ts. Prerendered pages get the default; the
		// browser switches them to the cookie's language after loading.
		language: building ? DEFAULT_LANGUAGE : parseLanguage(cookies.get(LANGUAGE_COOKIE))
	};
};
