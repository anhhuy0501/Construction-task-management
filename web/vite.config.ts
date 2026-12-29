import { defineConfig } from "vite";
export default defineConfig({
  server: { proxy: { "/v1": "http://127.0.0.1:8080" } },
  build: { outDir: "../internal/httpapi/static/dist", emptyOutDir: true },
});
