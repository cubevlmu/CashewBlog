#!/bin/sh
# Runs the single CashewBlog ASP.NET API & static gateway process on :8080.
set -eu

cd /app/api
exec dotnet CashewBlog.Api.dll
