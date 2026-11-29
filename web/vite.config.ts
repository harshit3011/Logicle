import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    // The app name and brand constants live in ../config/app.json, shared with the Go API.
    fs: { allow: [".."] },
    // In dev, the API runs on :8080 (`make dev`); proxy so the browser sees one origin.
    proxy: { "/api": "http://localhost:8080", "/og": "http://localhost:8080" },
  },
  test: { environment: "jsdom" },
});
