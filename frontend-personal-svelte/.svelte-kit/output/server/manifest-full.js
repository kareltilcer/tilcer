export const manifest = (() => {
function __memo(fn) {
	let value;
	return () => value ??= (value = fn());
}

return {
	appDir: "_app",
	appPath: "_app",
	assets: new Set(["favicon.png"]),
	mimeTypes: {".png":"image/png"},
	_: {
		client: {start:"_app/immutable/entry/start.B3Vf5R-l.js",app:"_app/immutable/entry/app.B6Xrr2Ji.js",imports:["_app/immutable/entry/start.B3Vf5R-l.js","_app/immutable/chunks/Cq4yw6FR.js","_app/immutable/chunks/68pDiPBE.js","_app/immutable/chunks/B4udUD9e.js","_app/immutable/entry/app.B6Xrr2Ji.js","_app/immutable/chunks/68pDiPBE.js","_app/immutable/chunks/CCbCIN0G.js","_app/immutable/chunks/Csh43I3V.js","_app/immutable/chunks/B4udUD9e.js","_app/immutable/chunks/BPIaRaKu.js","_app/immutable/chunks/DkUcb9I4.js"],stylesheets:[],fonts:[],uses_env_dynamic_public:false},
		nodes: [
			__memo(() => import('./nodes/0.js')),
			__memo(() => import('./nodes/1.js')),
			__memo(() => import('./nodes/2.js'))
		],
		remotes: {
			
		},
		routes: [
			{
				id: "/",
				pattern: /^\/$/,
				params: [],
				page: { layouts: [0,], errors: [1,], leaf: 2 },
				endpoint: null
			}
		],
		prerendered_routes: new Set([]),
		matchers: async () => {
			
			return {  };
		},
		server_assets: {}
	}
}
})();
