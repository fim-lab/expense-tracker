import type { Asset, AssetType } from '$lib/types';

/** Every asset type, in the order the dialog offers them. */
export const ASSET_TYPES: readonly AssetType[] = ['REAL_ESTATE', 'VEHICLE', 'OTHER'];

/** The sum of the assets' last valuations: what they add to total wealth. */
export function assetTotalInCents(assets: Asset[]): number {
	return assets.reduce((sum, a) => sum + a.valueInCents, 0);
}
