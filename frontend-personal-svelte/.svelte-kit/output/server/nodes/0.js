import * as universal from '../entries/pages/_layout.js';

export const index = 0;
let component_cache;
export const component = async () => component_cache ??= (await import('../entries/fallbacks/layout.svelte.js')).default;
export { universal };
export const universal_id = "src/routes/+layout.js";
export const imports = ["_app/immutable/nodes/0.BvacXE9w.js","_app/immutable/chunks/Csh43I3V.js","_app/immutable/chunks/68pDiPBE.js","_app/immutable/chunks/DkUcb9I4.js"];
export const stylesheets = [];
export const fonts = [];
