# Go Backlink Manager
A01 backend smoke CI passed: run 53138316823. Frontend and performance acceptance remain pending.
A02 offline import: normalize HTTP(S) URLs, deduplicate exact normalized submission URLs, reject malformed URLs. Imported pricing is unknown until verified.
Next: strict policy evidence, safe HTTP scanning, browser verification, multi-site profiles, backlink discovery, agent scheduling, frontend and monitoring.
No Python runtime dependency. SQLite WAL. Free hosted runner only. No production deployment or main merge. No credentials or private datasets in Git.

Verified supplemental staging smoke: 23290bcc, run 53318956018, 64 passed / 13 skipped, vet/build passed. Google Sheets staged candidates remain unverified; source-field repair and independent dataset validation required before public audit. A09 public acceptance is now verified; see below.

A09 public acceptance verified: commit 19bdedc8, smoke 53320567213 (64 passed / 13 skipped, vet/build passed), live 53320566598 (1 passed; real IANA-to-ICANN observed, negative absent). Next stage: daily site-scoped observation trend with bounded UTC dates and zero-filled gaps. Trend CI now verified; frontend, supplementary data quality and production release remain pending.

A09 historical trend verified: d7fe71d, run 53323083961, 65 passed / 13 skipped, vet/build passed. Next: optional loopback admin-token protected GET /api/v1/publication/report?site_id=ID&days=30 for the future React + Ant Design dashboard. Disabled unless BACKLINK_REPORTS_ENABLED=1; configure BACKLINK_REPORTS_TOKEN privately (minimum 32 non-whitespace bytes). Do not expose to public network. API CI now verified; frontend, RBAC and candidate data review remain pending.

Publication report HTTP API verified: dd504e8, run 53323835517, 66 passed / 13 skipped, vet/build passed. Next: local React + Ant Design dashboard in manager/web, same-origin loopback proxy, site ID/range/token, latest summary and daily trends. Frontend build, unit and synthetic Chromium fixture CI pending. Actual browser-to-Go integration, reproducible dependency lock, site list and RBAC remain pending; no production deployment or external publication.
