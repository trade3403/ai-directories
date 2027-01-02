# Local publication dashboard

Requires Node 22 and the Go manager. No production hosting is configured.

From manager, start the Go server with BACKLINK_REPORTS_ENABLED=1 and a privately generated BACKLINK_REPORTS_TOKEN (at least 32 non-whitespace bytes), using the existing local SQLite DB. The token must never be committed. The API remains disabled otherwise.

From manager/web:
- npm install
- npm run dev
- Open http://127.0.0.1:5173 and enter an existing site ID, date range and token.
- npm test
- npm run build
- npx playwright install chromium
- npm run test:browser

The dev server proxies the one report endpoint to 127.0.0.1:8080. The token is held only in page memory, not persisted. The test browser intercepts the report route with a synthetic fixture; actual browser-to-Go API integration, site list, RBAC, lockfile and production serving are future work. The trend counts observations, not distinct links. No submission, external login, or publication is possible from this dashboard.
