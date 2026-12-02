# Open Decisions Before Production Sign-off

These are genuine unresolved business or infrastructure decisions. The specs deliberately do not silently guess them.

| ID | Decision needed | Why it matters | Suggested owner | Priority |
|---|---|---|---|---|
| D-01 | What physical unit does `Quantity` represent, and can it vary by item? | Determines safe labels, comparisons, and totals | Production / ERP owner | High |
| D-02 | What are the exact operational meanings of `Created`, `Estimated`, `Reported as finished`, and `Ended`? | Prevents incorrect completion or production-rate claims | Production owner | High |
| D-03 | What does `Remain status` mean, especially `Material consumption`? | Prevents misleading status summaries | Production / ERP owner | Medium |
| D-04 | Are the six case-only Work Center pairs the same work centers? | Determines whether analytics group them together (via admin-managed `work_center_aliases`) | Production owner | High |
| D-05 | Does `Schedule date` represent planned date, due date, or another business date? | Determines chart labels and date-filter interpretation | Production / ERP owner | High |
| D-06 | Which specific cloud provider in Southeast Asia (`SG`, `MY`, or `ID`) and account owner are approved? | Region narrowed to SG/MY/ID; billing, compliance, and ownership remain to be finalized | IT / Security | Blocker |
| D-07 | **Resolved (2026-11-30):** Dual auth: local username/email + password AND Google OAuth 2.0 (pre-provisioned accounts only, no open self-signup). Confirm Google Workspace domain restriction if desired. | Determines OAuth client configuration and domain allowlist | IT | Resolved (verify domain rule) |
| D-08 | Who may upload and apply imports? Should a second person approve an import? | Defines separation of duties and permissions | Production Manager / IT | High |
| D-09 | Should records missing from a full export be marked absent from the latest snapshot immediately after approval, or reviewed individually? | Defines snapshot replacement policy | Production / ERP owner | High |
| D-10 | Does the Excel export contain a trusted export timestamp or export ID outside the visible columns? | Enables stale-export detection | ERP owner | High |
| D-11 | **Clarified (2026-11-30):** Export/import frequency is minimal (infrequent batch uploads). Confirm approximate cadence (e.g., weekly/monthly) for operational SLA. | Confirms low DB growth so per-batch snapshot rows can be retained for Dashboard File Switcher & Compare Mode | Production / ERP owner | Low |
| D-12 | What are the original-file and history retention requirements? | Determines object storage lifecycle and database retention | IT / Records owner | High |
| D-13 | What are required backup retention, RPO, and RTO? | Determines recovery design and cost | IT | High |
| D-14 | **Updated (2026-11-30):** Merged `supervisor` into `viewer` → 3 roles (`admin`, `production_manager`, `viewer`), where `viewer` includes report download. Pending formal management sign-off. | Controls data exposure and import rights | Management / IT | Medium |
| D-15 | Which domain, company name, logo, and visual identity should be used? | Branding and deployment | Project owner | Medium |
| D-16 | **Clarified (2026-11-30):** Original `.xlsx` files are stored in private S3 and downloadable directly; filtered views export as `.xlsx` matching source columns. Confirm if PDF/CSV is needed later. | Determines report implementation scope | Production Manager | Low |
| D-17 | What is the expected number of concurrent users and acceptable response time? | Validates initial infrastructure sizing | IT / Project owner | Medium |
| D-18 | Are Work Center and Item lists managed master data, or should the app derive them from the latest export? | Determines whether users can edit master records (aside from Work Center aliases) | ERP owner | Medium |
| D-19 | **Resolved (2026-11-30):** `Production` is globally unique. | Confirms `production_code TEXT PRIMARY KEY` without composite Pool key | ERP owner | Resolved |

## Working assumptions used by the draft plan

- Dual authentication (local username/email + password with Argon2id, plus Google OAuth 2.0 for pre-provisioned active users) is the implementation baseline.
- Three application roles (`admin`, `production_manager`, `viewer`) are used; `supervisor` is merged into `viewer` because both share read + report-export permissions.
- Cloud deployment targets Southeast Asia (`SG`, `MY`, or `ID` region).
- `Production` is globally unique across exports (`production_code` primary key).
- Import frequency is low, allowing per-batch normalized snapshot rows to be retained for Dashboard File/Snapshot switching and side-by-side comparison.
- A full export is authoritative only after an authorized user explicitly confirms that it is the latest complete export.
- Missing source records are soft-marked as absent from the latest snapshot; they are never hard-deleted by import.
- The application is a cloud-hosted web app; the origin/database are not directly exposed to the public internet.
- The source workbook is a historical sample and must be refreshed before go-live because its latest schedule date is 2026-05-30.
