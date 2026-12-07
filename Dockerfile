# syntax=docker/dockerfile:1.7
#
# CashewBlog application image: ASP.NET API + unified static Vue 3 frontend (public + admin).
# PostgreSQL is external and configured through the first-run /setup wizard.

ARG NODE_VERSION=24
ARG DOTNET_VERSION=10.0

# ---- 1. Unified Static Frontend (Vue 3 + Vuetify 3) -------------------------------
FROM node:${NODE_VERSION}-alpine AS frontend
ENV PNPM_HOME=/pnpm PATH=/pnpm:$PATH
RUN corepack enable
WORKDIR /repo
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY apps/frontend/package.json apps/frontend/package.json
RUN apk add --no-cache libc6-compat
RUN --mount=type=cache,id=pnpm,target=/pnpm/store pnpm install --frozen-lockfile
COPY apps/frontend apps/frontend
COPY apps/shared apps/shared
RUN pnpm --filter @cashewblog/frontend build

# ---- 2. ASP.NET API ---------------------------------------------------------------
FROM mcr.microsoft.com/dotnet/sdk:${DOTNET_VERSION}-alpine AS api
WORKDIR /repo
COPY Directory.Build.props Directory.Packages.props CashewBlog.slnx ./
COPY src src
COPY apps/shared apps/shared
# global.json (local SDK pin) is intentionally not copied: the image ships its own SDK.
RUN dotnet publish src/CashewBlog.Api/CashewBlog.Api.csproj -c Release -o /out/api \
    /p:UseAppHost=false /p:DebugType=None /p:DebugSymbols=false \
    /p:WarningsNotAsErrors=NU1902%3BNU1903

# ---- 3. Runtime (No Node.js, No node_modules) -------------------------------------
FROM mcr.microsoft.com/dotnet/aspnet:${DOTNET_VERSION}-alpine AS runtime
RUN apk add --no-cache icu-libs tzdata tini

WORKDIR /app
COPY --from=api /out/api ./api
COPY --from=frontend /repo/apps/frontend/dist ./api/wwwroot
COPY docker/entrypoint.sh /usr/local/bin/cashewblog-entrypoint
RUN chmod +x /usr/local/bin/cashewblog-entrypoint \
 && mkdir -p /data /uploads

ENV ASPNETCORE_URLS=http://+:8080 \
    CASHEWBLOG_DATA_DIR=/data \
    CASHEWBLOG_UPLOADS_DIR=/uploads

VOLUME ["/data", "/uploads"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/health/live || exit 1

ENTRYPOINT ["/usr/bin/tini", "--", "/usr/local/bin/cashewblog-entrypoint"]
