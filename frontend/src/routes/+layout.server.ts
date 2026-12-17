import { building } from '$app/environment';
import { env } from '$env/dynamic/private';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async () => {
	return {
		// The import is a migration aid, offered in the settings dialog only where
		// it is switched on. Prerendered pages (the login) cannot read the runtime env.
		showImport: !building && env.SHOW_IMPORT_SETTING === 'true'
	};
};
