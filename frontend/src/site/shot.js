// @ts-nocheck
// Not from the site. The ladder's Share button calls openShare(); the app answers with its own dialog
// (components/ShareImage.svelte), which draws with the site's code in shot.draw.js. The website's dialog
// saves through the browser and prints the page's own address, neither of which works inside the app.
let handler = null;
export const onShare = (fn) => { handler = fn; };
export const openShare = (opts) => handler?.(opts);
