import { fileURLToPath, URL } from "node:url";
import { cp, mkdir } from "node:fs/promises";
import vue from "@vitejs/plugin-vue";
import vuetify from "vite-plugin-vuetify";
import legacy from "@vitejs/plugin-legacy";
import { defineConfig } from "vitest/config";

const gateway = process.env.CASHEWBLOG_GATEWAY ?? "http://127.0.0.1:8080";

export default defineConfig({
  base: "/",
  plugins: [
    vue(),
    vuetify({ autoImport: true }),
    legacy({
      targets: ["defaults", "not IE 11", "iOS >= 13", "Chrome >= 80"],
    }),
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
    {
      name: "stage-frontend-dev-build",
      async closeBundle() {
        if (process.env.CASHEWBLOG_STAGE_FRONTEND !== "1") return;
        const target = fileURLToPath(
          new URL("../../src/CashewBlog.Api/wwwroot/", import.meta.url),
        );
        const source = fileURLToPath(new URL("./dist/", import.meta.url));
        for (let attempt = 1; attempt <= 2; attempt++) {
          try {
            await mkdir(target, { recursive: true });
            await cp(source, target, { recursive: true });
            console.log("[CashewBlog] Frontend updated — refresh browser.");
            return;
          } catch (error) {
            if (attempt === 2)
              console.warn(
                `[CashewBlog] Could not stage the frontend build (${(error as Error).message}); it will be retried on the next rebuild.`,
              );
            else await new Promise((resolve) => setTimeout(resolve, 300));
          }
        }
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
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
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
