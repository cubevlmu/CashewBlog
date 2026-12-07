import { spawn } from "node:child_process";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { createServer } from "node:net";

const root = fileURLToPath(new URL("../", import.meta.url));
const frontend = join(root, "apps/frontend");
const frontendRequire = createRequire(join(frontend, "package.json"));
const vite = join(
  dirname(frontendRequire.resolve("vite/package.json")),
  "bin/vite.js",
);
const port = Number(process.env.CASHEWBLOG_PORT ?? 8080);
if (!Number.isInteger(port) || port <= 0 || port >= 65536) {
  throw new Error("Use a valid CASHEWBLOG_PORT value.");
}
const origin = `http://127.0.0.1:${port}`;
const apiArtifacts = join(root, ".local-dev", `api-${port}`);
const children = new Set();
let stopping = false;

async function available(targetPort) {
  await new Promise((resolve, reject) => {
    const server = createServer();
    server.once("error", () =>
      reject(
        new Error(
          `Port ${targetPort} is occupied. Stop the old dev:api terminal or choose another CASHEWBLOG_PORT.`,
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
function run(command, args, cwd = root) {
  return new Promise((resolve, reject) => {
    const child = launch(command, args, cwd);
    child.once("error", reject);
    child.once("exit", (code) =>
      code === 0
        ? resolve()
        : reject(new Error(`${command} exited with ${code}`)),
    );
  });
}
async function stop(code = 0) {
  if (stopping) return;
  stopping = true;
  console.log("\n[CashewBlog] Stopping development processes…");
  await Promise.all(
    [...children].map(
      (child) =>
        new Promise((resolve) => {
          if (!child.pid) return resolve();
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
            child.kill("SIGTERM");
            setTimeout(() => {
              child.kill("SIGKILL");
              resolve();
            }, 4000).unref();
          }
        }),
    ),
  );
  process.exit(code);
}
function supervise(child) {
  child.once("error", (error) => {
    console.error(error.message);
    void stop(1);
  });
  child.once("exit", (code) => {
    if (!stopping) {
      console.error(
        "[CashewBlog] A service stopped; shutting down the others.",
      );
      void stop(code || 1);
    }
  });
}
process.once("SIGINT", () => void stop());
process.once("SIGTERM", () => void stop());

try {
  await available(port);
  console.log("[CashewBlog] Building the unified frontend…");
  await run(process.execPath, [vite, "build", "--logLevel", "warn"], frontend);
  await run(process.execPath, [join(root, "tools/stage-frontend.mjs")]);
  console.log("[CashewBlog] Building the API…");
  await run("dotnet", [
    "build",
    "src/CashewBlog.Api",
    "--artifacts-path",
    apiArtifacts,
    "-p:UseAppHost=false",
    "--nologo",
    "--verbosity",
    "quiet",
  ]);
  supervise(
    launch(
      "dotnet",
      [
        join(apiArtifacts, "bin/CashewBlog.Api/debug/CashewBlog.Api.dll"),
        "--urls",
        origin,
      ],
      join(root, "src/CashewBlog.Api"),
    ),
  );
  supervise(
    launch(
      process.execPath,
      [vite, "build", "--watch", "--logLevel", "warn"],
      frontend,
      { CASHEWBLOG_STAGE_FRONTEND: "1" },
    ),
  );
  console.log(
    `\n[CashewBlog] One entry point: ${origin}\n  Public: ${origin}/\n  Setup: ${origin}/setup\n  Admin: ${origin}/admin\n  Frontend edits rebuild automatically; refresh the browser after rebuilding.\n  Ctrl+C stops both development processes.\n`,
  );
} catch (error) {
  console.error(`[CashewBlog] ${error.message}`);
  await stop(1);
}
