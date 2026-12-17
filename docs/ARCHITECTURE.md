# Technical Architecture

## Runtime
One Go codebase with two commands:
- `idx-scanner serve`: HTTP API
- `idx-scanner sync`: scheduled market-data synchronization

The API and sync worker share configuration, provider clients, validation and repositories. They can run as separate systemd units.

## Request flow
Browser -> Nginx -> Svelte static assets
Browser -> Nginx /api -> Go API -> MySQL

## Backend modules
- config
- database
- marketdata/providers
- marketdata/validation
- instruments
- sync
- health

## Frontend
Svelte 5 + Vite + TypeScript. Build output is static and served by Nginx. Node.js is not required on the production VPS to serve the frontend.

## Security baseline
- Bind Go API to loopback behind Nginx.
- Use a dedicated MySQL application account with least privilege.
- Use parameterized SQL.
- Keep provider keys in server-side environment files.
- Run service as a non-root user.
- Use TLS at Nginx/Cloudflare edge as configured.
- Apply request timeouts, body limits and rate limits before exposing authenticated endpoints.

## Data source policy
DataCedar is primary. API.co.id remains fallback only after its live response schema, pagination, quota and symbol mapping have been verified. Do not silently merge different adjustment modes or accept unvalidated fallback values.
