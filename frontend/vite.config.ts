import { rmSync } from "node:fs";
import { resolve } from "node:path";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// The team's API and chain run in Docker Compose (../compose.yaml). The browser
// reaches both through this origin: the API sends no CORS headers.
const API = process.env.LOYALTYHUB_API ?? "http://127.0.0.1:8080";
const RPC = process.env.LOYALTYHUB_RPC ?? "http://127.0.0.1:8545";

// Mode "static" builds the public landing only (dist-static/), without the 9.2 MB bookshop clip.
const HEAVY_CLIP = "video/4860892-hd_1366_720_25fps.mp4";

export default defineConfig(({ mode }) => ({
  plugins: [
    react(),
    {
      name: "drop-heavy-clip",
      apply: "build",
      closeBundle() {
        if (mode === "static") rmSync(resolve("dist-static", HEAVY_CLIP), { force: true });
      },
    },
  ],
  build: { outDir: mode === "static" ? "dist-static" : "dist", emptyOutDir: true },
  server: {
    port: 5173,
    proxy: {
      "/api": { target: API, changeOrigin: true },
      "/rpc": { target: RPC, changeOrigin: true, rewrite: () => "/" },
    },
  },
  preview: {
    port: 4173,
    proxy: {
      "/api": { target: API, changeOrigin: true },
      "/rpc": { target: RPC, changeOrigin: true, rewrite: () => "/" },
    },
  },
  test: { environment: "node", include: ["src/**/*.test.ts"] },
}));
