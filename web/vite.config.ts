import { defineConfig, type Plugin } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import app from "../config/app.json" with { type: "json" };

/**
 * Fills %APP_NAME% and %TAGLINE% in index.html from config/app.json (shared with the API).
 *
 * %SITE_URL% is left in the production build on purpose: the Go server fills it from APP_URL at
 * startup, so the same image serves any domain. The dev server fills it with its own origin.
 */
function brandHtml(): Plugin {
  const esc = (s: string) => s.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;");
  const vars: Record<string, string> = { APP_NAME: app.name, TAGLINE: app.tagline };
  return {
    name: "logicle-brand-html",
    transformIndexHtml(html, ctx) {
      let out = html.replace(/%(APP_NAME|TAGLINE)%/g, (_, k: string) => esc(vars[k]!));
      if (ctx.server) out = out.replace(/%SITE_URL%/g, "http://localhost:5173");
      return out;
    },
  };
}

export default defineConfig({
  plugins: [react(), tailwindcss(), brandHtml()],
  build: {
    // Embedded into the Go binary (internal/webui, `go build -tags embedweb`).
    outDir: "../internal/webui/dist",
    emptyOutDir: true,
  },
  server: {
    port: 5173,
    // The app name and brand constants live in ../config/app.json, shared with the Go API.
    fs: { allow: [".."] },
    // In dev, the API runs on :8080 (`make dev` or `make serve`); proxy so the browser sees one origin.
    proxy: { "/api": "http://localhost:8080", "/og": "http://localhost:8080" },
  },
  test: { environment: "jsdom" },
});
