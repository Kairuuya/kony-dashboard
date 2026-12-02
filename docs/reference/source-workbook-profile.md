# Source Workbook Profile

**File inspected:** `Data Ax Sistem (1).xlsx`  
**Inspection date:** 2026-11-29  
**Worksheet:** `Sheet1`  
**Workbook range:** `A1:L16378`  
**Status:** Observed facts from the uploaded workbook, not assumptions about the factory process.

## Dataset shape

- Data rows: **16,377**
- Columns: **12**
- Schedule Date range: **2023-01-03 through 2026-05-30**
- `Production`: 16,377 non-empty values; 16,377 distinct; no duplicates in this file.
- `Item number`: 518 distinct values; no blanks.
- `Text`: 525 distinct values; no blanks.
- `Item name`: 518 distinct values; no blanks.
- `Quantity`: 16,377 numeric values; observed range 1–13,500. Unit is not specified.
- `Status`: 4 distinct values.
- `Remain status`: 16,349 non-empty; 28 blank; 2 distinct non-empty values.
- `Pool`: one observed value, `Kony`.
- `Work center`: 37 distinct raw labels; 31 distinct keys if case alone is ignored, pending business confirmation.
- `Production Batch`: 4 distinct values (`1`, `2`, `3`, `4`), held as text.
- `Schedule date`: 989 distinct date values; every row has a value.
- `ModuleID`: 16,363 non-empty; 14 blank; 9 distinct non-empty values.

## Source columns and handling

| Source column | Observed values / type | Import handling |
|---|---|---|
| `Production` | Text-like production identifier; 16,377 unique | Required; store as text; candidate business key; recheck uniqueness every import |
| `Item number` | Text-like code; 518 distinct | Required; store as text to preserve leading zeros |
| `Text` | Product/order description; 525 distinct | Required; preserve independently from `Item name` |
| `Quantity` | Numeric; 1–13,500 | Required numeric; store as `NUMERIC(18,3)`; unit unconfirmed |
| `Status` | Ended, Estimated, Created, Reported as finished | Required; preserve raw string; do not infer business meaning |
| `Remain status` | Ended, Material consumption, or blank | Nullable; preserve raw string |
| `Pool` | Only `Kony` in this file | Required; preserve raw string |
| `Work center` | 37 raw labels | Required; preserve raw value; maintain a normalized key for cautious grouping |
| `Production Batch` | 1–4 | Required; store as text |
| `Schedule date` | Excel date serial in inspected cell values | Required; convert to SQL `DATE` |
| `ModuleID` | 9 values plus 14 blanks | Nullable; preserve raw string |
| `Item name` | 518 distinct names | Required; keep separate from `Text` |

## Status counts

| Status | Rows |
|---|---:|
| Ended | 16,297 |
| Estimated | 37 |
| Created | 28 |
| Reported as finished | 15 |
| **Total** | **16,377** |

## Remain status counts

| Value | Rows |
|---|---:|
| Ended | 16,312 |
| Material consumption | 37 |
| Blank | 28 |
| **Total** | **16,377** |

## ModuleID counts

| Value | Rows |
|---|---:|
| KONY | 4,212 |
| REP W/B | 3,359 |
| RTL S/B | 3,307 |
| RTL W/B | 2,801 |
| RTL THN | 1,264 |
| REP S/B | 885 |
| KONY EPI | 269 |
| PD-W/B | 259 |
| SOLVENT | 7 |
| Blank | 14 |

## Work-center casing observation

Six pairs differ only by casing in the source:

- `KONY-41` / `Kony-41`
- `KONY-42` / `Kony-42`
- `KONY-51` / `Kony-51`
- `KONY-52` / `Kony-52`
- `KONY-92` / `Kony-92`
- `KONY-95` / `Kony-95`

The technical design preserves the original labels and creates a case-folded diagnostic key (31 candidate groups from 37 raw labels). The company must confirm whether each pair represents the same physical/administrative work center before presenting a merged canonical label. Until then, dashboard groupings remain case-preserving and show a data-quality warning.

## Data interpretation cautions

1. The latest `Schedule date` in this workbook is **2026-05-30**. As of the inspection date (2026-11-29), this workbook alone does not establish that the source is current. Obtain a fresh full export before a production pilot.
2. The workbook does not state the physical unit for `Quantity`.
3. The workbook does not define what `Ended`, `Estimated`, `Created`, `Reported as finished`, or `Material consumption` mean operationally.
4. `Schedule date` is a date field; it is not evidence of actual machine execution time.
5. There is no runtime, downtime, ideal cycle time, good quantity, reject quantity, alarm history, or machine-state timeline in this file.
6. `Text` and `Item name` are not interchangeable: their distinct counts differ. Keep both fields.
