@echo off
setlocal EnableExtensions

cd /d "%~dp0.."

where go >nul 2>nul
if errorlevel 1 (
  echo [CashewBlog] Error: Go is not installed or not in PATH.
  exit /b 1
)

where node >nul 2>nul
if errorlevel 1 (
  echo [CashewBlog] Error: Node.js is not installed or not in PATH.
  exit /b 1
)

if not exist "web\node_modules\vite\package.json" (
  echo [CashewBlog] Installing frontend dependencies in web\...
  call npx --yes pnpm@10.18.0 --dir web install
  if errorlevel 1 exit /b 1
)

node tools\dev.mjs %*
exit /b %errorlevel%
