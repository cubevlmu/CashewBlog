import { fileURLToPath, URL } from "node:url";
import vue from "@vitejs/plugin-vue";
import vuetify from "vite-plugin-vuetify";
import tailwindcss from "@tailwindcss/vite";
import legacy from "@vitejs/plugin-legacy";
import { defineConfig } from "vitest/config";

const gateway = process.env.CASHEWBLOG_GATEWAY ?? "http://127.0.0.1:8080";
const fastBuild = process.env.CASHEWBLOG_FAST_BUILD === "1";

export default defineConfig({
  base: "/",
  plugins: [
    vue(),
    tailwindcss(),
    vuetify({ autoImport: true }),
    ...(fastBuild
      ? []
      : [
          legacy({
            targets: ["defaults", "not IE 11", "iOS >= 13", "Chrome >= 80"],
          }),
        ]),
    {
      name: "cashewblog-dev-history-fallback",
      configureServer(server) {
        server.middlewares.use((req, _res, next) => {
          const url = req.url?.split("?")[0] ?? "";
          if (
            (url === "/admin" ||
              url.startsWith("/admin/") ||
              url === "/setup" ||
              url.startsWith("/setup/")) &&
            !url.includes(".")
          ) {
            req.url = "/admin.html";
          }
          next();
        });
      },
    },
  ],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  server: {
    port: 5174,
    proxy: {
      "/api": { target: gateway, changeOrigin: false },
      "/uploads": { target: gateway, changeOrigin: false },
      "/rss.xml": { target: gateway, changeOrigin: false },
      "/sitemap.xml": { target: gateway, changeOrigin: false },
      "/robots.txt": { target: gateway, changeOrigin: false },
      "/health": { target: gateway, changeOrigin: false },
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: !fastBuild,
    chunkSizeWarningLimit: 4096,
    rollupOptions: {
      input: {
        main: fileURLToPath(new URL("./index.html", import.meta.url)),
        admin: fileURLToPath(new URL("./admin.html", import.meta.url)),
      },
    },
  },
  test: {
    include: ["tests/**/*.test.ts"],
    environment: "node",
    server: { deps: { inline: ["@material/material-color-utilities"] } },
  },
});
