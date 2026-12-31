import { pages } from "@cplieger/pages/vite";

export default { plugins: [pages({ api: "docs/openapi.json" })] };
