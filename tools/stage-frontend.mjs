import { cp, mkdir, rm } from "node:fs/promises";
const source = new URL("../apps/frontend/dist/", import.meta.url);
const target = new URL("../src/CashewBlog.Api/wwwroot/", import.meta.url);
await rm(target, { recursive: true, force: true });
await mkdir(target, { recursive: true });
await cp(source, target, { recursive: true });
console.log("Frontend build copied into ASP.NET wwwroot.");
