# Kony Dashboard agent rules

## ERP data and Repacking

- `raw_ax` is the immutable ERP source of truth. Do not edit or delete its rows during imports, reviews, or Repacking edits. Store user corrections and exclusions in application-owned tables.
- Include orders only when their registered Work Center is active and has machine type `packing`. Keep any dual-use Work Center activity explicitly classified as Packing or Proses.
- Match Work Center aliases case-insensitively and without relying on punctuation, but preserve the source value and the chosen canonical master value separately.
- Use `raw_ax` for Production Order, Item Number, Item Packing, Qty, Work Center, and Tanggal. Cycle Time masters supply only packing standards such as CT Standard, MP Minimum, and Berat/Kms.
- Do not infer or silently copy a Cycle Time standard from another Work Center. Show references for review and require the user's explicit choice before applying one.
- Keep ERP import, actual production input, activity logs, and master data separate. Never overwrite ERP values with actual values.

## Packing calculations

- CT Standard is the master cycle time in seconds. CT Aktual is the crew-adjusted estimate shown by the application.
- MP Minimum is the standard crew size stored with the Cycle Time master. It is not the actual MP assigned to an order. Display it as MP Minimum wherever it is surfaced; the Orders column MP and Nama MP describe actual assigned people.
- Target rules for the [Packing refactor](packing/README.md) follow. The current code may still implement earlier rules. Use the shared [acceptance examples](packing/04-qa.md) when changing calculations.
- Order Loading Hours (jam-orang) = ERP Qty × distinct actual assigned employee IDs on that order × CT Standard (seconds) ÷ 3,600. Sum each ERP order once. If MP is missing, leave loading unavailable, exclude it from the numerator, mark WHE provisional and show the missing count. Never substitute MP Minimum.
- Daily Working Hours = sum of regular and overtime hours for all Packing attendees on that factory date, once per employee ID, including those without an order. Default regular hours to 8 on attendance entry. Never infer attendance from a missing record.
- Daily WHE (%) = 100 × (order loading + activity loading) ÷ Working Hours for the entire Packing team on that date. Show unavailable for a zero or missing denominator. Work Center filters affect machine metrics only. Keep the daily WHE numerator and denominator independent of machine, search, sorting and pagination.
- Packing Activity duration is stored and entered in seconds. The activity log displays Tanggal, Aktivitas, Work Center, Waktu (s), MP, and Nama MP. Activity MP is the count of selected names; prioritize people already assigned to orders on that date. Activity Loading Hours = Waktu (s) × MP standar from the activity master × kejadian ÷ 3,600. Names and MP on an activity log are descriptive only and must never be added to order Working Hours, WHE headcount, or other people calculations. Activity Loading Hours may contribute to Packing loading totals only when the activity is classified as Packing.
- Activity masters may be scoped to one active Packing Work Center or left blank to apply generically to all Work Centers. A specified Work Center must resolve to an active Packing master.
- Plan (Kg) comes from ERP Qty multiplied by master Berat/Kms. Actual quantity and measured Aktual (Kg) are actual production inputs. Loss Packing (Kg) is derived from the difference between Plan and Aktual, with excess output reported separately.
- Keep missing master data visible in review and make user choices explicit. Never silently convert an unresolved order into a different item or Work Center.

## Shared Packing labels

Use these labels consistently in tables, filters, dialogs, detail views, import review, and dashboard:

| Meaning | Label |
| --- | --- |
| ERP scheduled date | Tanggal |
| ERP production identifier | Production Order |
| ERP item code | Item Number |
| ERP item display name | Item Packing |
| ERP production quantity | Qty |
| Work center | Work Center |
| Master cycle time | CT Standard (s) |
| Crew-adjusted cycle time estimate | CT Aktual (s) |
| Actual assigned people count | MP |
| Actual assigned people names | Nama MP |
| Cycle Time standard crew size | MP Minimum |
| Daily loading | Loading Hours |
| Daily work capacity | Working Hours |
| Daily efficiency | WHE (%) |
| Master package weight | Berat/Kms (Kg) |
| Actual packed quantity | Aktual Qty |
| Planned packed weight | Plan (Kg) |
| Measured/derived packed weight | Aktual (Kg) |
| Per-package loss | Loss/Kms (Kg) |
| Total packing loss | Loss Packing (Kg) |

Label calculated fields as calculated and keep them read-only. Orders and Activities use the attendance list for the work date. Authorized users can confirm attendance inline without losing a draft. Prefer attendance over order history when suggesting people.

Place search and the add action in the same toolbar as the table filters. Repacking CRUD tables share selection and context menu behavior. Select all applies to the filtered results across pages. When a selection is active, the context menu offers actions for that selection. Use a confirmation dialog for deleting data or resetting order actuals, with separate labels for the two operations.

Keep selected IDs across filter, page, sort and layout changes. Show hidden selections before bulk actions. Follow [the UI plan](packing/02-ui.md) for accessible table, form, theme and chart behavior.

## Harness Skills

The Harness Skills repository is installed at [`harness-skills/`](harness-skills/). For Harness work, first read its `AGENTS.md`, then the selected skill's `SKILL.md` and any linked shared files. The skills require the relevant Harness MCP or supported CLI and do not imply that this project has Harness credentials or resources configured.
