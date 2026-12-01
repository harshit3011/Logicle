import { defineConfig, type Plugin } from "vitest/config";
import { loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import app from "../config/app.json" with { type: "json" };

/**
 * Fills %APP_NAME%, %TAGLINE%, %SITE_URL% and %API_URL% in index.html from config/app.json (shared
 * with the API) and VITE_API_URL. API_URL is where crawlers fetch /og/daily.png: the API's own
 * origin when it's deployed separately, else the site itself (same-origin proxy).
 */
function brandHtml(apiUrl: string): Plugin {
  const site = app.siteUrl.replace(/\/+$/, "");
  const vars: Record<string, string> = {
    APP_NAME: app.name,
    TAGLINE: app.tagline,
    SITE_URL: site,
    API_URL: apiUrl.replace(/\/+$/, "") || site,
  };
  const esc = (s: string) => s.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;");
  return {
    name: "logicle-brand-html",
    transformIndexHtml: (html) => html.replace(/%(APP_NAME|TAGLINE|SITE_URL|API_URL)%/g, (_, k: string) => esc(vars[k]!)),
  };
}

export default defineConfig(({ mode }) => ({
  plugins: [react(), tailwindcss(), brandHtml(loadEnv(mode, ".", "VITE_").VITE_API_URL ?? "")],
  server: {
    port: 5173,
    // The app name and brand constants live in ../config/app.json, shared with the Go API.
    fs: { allow: [".."] },
    // In dev, the API runs on :8080 (`make dev`); proxy so the browser sees one origin.
    proxy: { "/api": "http://localhost:8080", "/og": "http://localhost:8080" },
  },
  test: { environment: "jsdom" },
}));
