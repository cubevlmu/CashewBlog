import { spawn } from "node:child_process";
import { existsSync, mkdirSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { createServer } from "node:net";

const root = fileURLToPath(new URL("../", import.meta.url));
const frontend = join(root, "web");
const distDir = join(frontend, "dist");
const devDir = join(root, ".local-dev");
const serverBin = join(
  devDir,
  process.platform === "win32" ? "cashew.exe" : "cashew",
);
const port = Number(process.env.CASHEWBLOG_PORT ?? 8080);
if (!Number.isInteger(port) || port <= 0 || port >= 65536) {
  throw new Error("Use a valid CASHEWBLOG_PORT value.");
}
const origin = `http://127.0.0.1:${port}`;
const children = new Set();
let stopping = false;

async function available(targetPort) {
  await new Promise((resolve, reject) => {
    const server = createServer();
    server.once("error", () =>
      reject(
        new Error(
          `Port ${targetPort} is occupied. Stop the existing server or choose another CASHEWBLOG_PORT.`,
        ),
      ),
    );
    server.listen(targetPort, "127.0.0.1", () => server.close(resolve));
  });
}

function launch(command, args, cwd = root, extraEnv = {}) {
  const child = spawn(command, args, {
    cwd,
    env: { ...process.env, ...extraEnv },
    stdio: "inherit",
    windowsHide: true,
  });
  children.add(child);
  child.once("exit", () => children.delete(child));
  return child;
}

function run(command, args, cwd = root, extraEnv = {}) {
  return new Promise((resolve, reject) => {
    const child = launch(command, args, cwd, extraEnv);
    child.once("error", reject);
    child.once("exit", (code) =>
      code === 0
        ? resolve()
        : reject(new Error(`${command} exited with ${code}`)),
    );
  });
}

function killChildrenSync(sig = "SIGTERM") {
  for (const child of children) {
    if (!child.pid) continue;
    try {
      child.kill(sig);
    } catch {}
  }
}

async function stop(code = 0) {
  if (stopping) return;
  stopping = true;
  console.log("\n[CashewBlog] Stopping development processes…");
  await Promise.all(
    [...children].map(
      (child) =>
        new Promise((resolve) => {
          if (!child.pid || child.exitCode !== null) return resolve();
          if (process.platform === "win32") {
            const killer = spawn(
              "taskkill.exe",
              ["/PID", String(child.pid), "/T", "/F"],
              { windowsHide: true, stdio: "ignore" },
            );
            killer.once("error", resolve);
            killer.once("exit", resolve);
          } else {
            child.once("exit", resolve);
            try {
              child.kill("SIGTERM");
            } catch {
              return resolve();
            }
            setTimeout(() => {
              try {
                child.kill("SIGKILL");
              } catch {}
              resolve();
            }, 2000).unref();
          }
        }),
    ),
  );
  process.exit(code);
}

function supervise(child, name) {
  child.once("error", (error) => {
    console.error(`[CashewBlog] ${name} failed: ${error.message}`);
    void stop(1);
  });
  child.once("exit", (code, signal) => {
    if (!stopping) {
      if (signal === "SIGINT" || signal === "SIGTERM") {
        void stop(0);
        return;
      }
      console.error(`[CashewBlog] ${name} exited (${code}); shutting down.`);
      void stop(code || 1);
    }
  });
}

process.once("SIGINT", () => {
  killChildrenSync("SIGINT");
  void stop(0);
});
process.once("SIGTERM", () => {
  killChildrenSync("SIGTERM");
  void stop(0);
});
process.once("SIGHUP", () => {
  killChildrenSync("SIGTERM");
  void stop(0);
});
process.once("exit", () => {
  killChildrenSync("SIGKILL");
});

try {
  await available(port);

  const viteCheck = join(frontend, "node_modules", "vite", "package.json");
  if (!existsSync(viteCheck)) {
    console.log("[CashewBlog] Installing frontend dependencies in web/…");
    const pnpmCmd = process.platform === "win32" ? "npx.cmd" : "npx";
    await run(pnpmCmd, ["--yes", "pnpm@10.18.0", "--dir", frontend, "install"], root);
  }

  const frontendRequire = createRequire(join(frontend, "package.json"));
  const vite = join(
    dirname(frontendRequire.resolve("vite/package.json")),
    "bin/vite.js",
  );

  const fastEnv = { CASHEWBLOG_FAST_BUILD: "1" };
  console.log("[CashewBlog] Building frontend (dev fast mode)…");
  await run(process.execPath, [vite, "build", "--logLevel", "warn"], frontend, fastEnv);

  mkdirSync(devDir, { recursive: true });
  console.log("[CashewBlog] Building Go backend binary…");
  await run("go", ["build", "-o", serverBin, "./cmd/cashew"], root);

  console.log("[CashewBlog] Starting Go backend + frontend watch…");
  supervise(
    launch(serverBin, [], root, {
      CASHEWBLOG_PORT: String(port),
      CASHEWBLOG_WEB_DIST_DIR: distDir,
      CASHEWBLOG_PARENT_PID: String(process.pid),
      GIN_MODE: process.env.GIN_MODE || "debug",
    }),
    "go-backend",
  );
  supervise(
    launch(
      process.execPath,
      [vite, "build", "--watch", "--logLevel", "warn"],
      frontend,
      fastEnv,
    ),
    "vite-watch",
  );

  console.log(
    `\n[CashewBlog] Ready at ${origin}\n  Public: ${origin}/\n  Setup:  ${origin}/setup\n  Admin:  ${origin}/admin\n  Ctrl+C stops both Go and Vite.\n`,
  );
} catch (error) {
  console.error(`[CashewBlog] ${error.message}`);
  await stop(1);
}
