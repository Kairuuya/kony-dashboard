import { writeFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import ExcelJS from 'exceljs';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const INPUT_XLSX = path.resolve(__dirname, '../Project KONY Dashboard - UAT 02.xlsm');
const OUTPUT_JSON = path.resolve(__dirname, 'raw.json');

/**
 * Normalize an ExcelJS cell value into a JSON-serializable primitive.
 */
function normalizeCellValue(rawValue) {
  if (rawValue === undefined || rawValue === null) {
    return null;
  }

  if (rawValue instanceof Date) {
    const isMidnightUTC =
      rawValue.getUTCHours() === 0 &&
      rawValue.getUTCMinutes() === 0 &&
      rawValue.getUTCSeconds() === 0 &&
      rawValue.getUTCMilliseconds() === 0;
    return isMidnightUTC
      ? rawValue.toISOString().slice(0, 10)
      : rawValue.toISOString();
  }

  if (typeof rawValue === 'object') {
    if ('formula' in rawValue || 'sharedFormula' in rawValue) {
      return normalizeCellValue(rawValue.result ?? null);
    }
    if (Array.isArray(rawValue.richText)) {
      return rawValue.richText.map((part) => part.text ?? '').join('');
    }
    if ('text' in rawValue && 'hyperlink' in rawValue) {
      return rawValue.text ?? rawValue.hyperlink ?? null;
    }
    if ('error' in rawValue) {
      return null;
    }
  }

  return rawValue;
}

/**
 * Convert an Excel workbook into a nested object:
 * { [sheetName]: { [columnName]: value[] } }
 */
async function importExcelToNestedJson(inputPath, outputPath) {
  const workbook = new ExcelJS.Workbook();
  await workbook.xlsx.readFile(inputPath);

  const result = {};

  for (const worksheet of workbook.worksheets) {
    const headerRow = worksheet.getRow(1);
    const columns = [];
    const seenNames = new Map();

    headerRow.eachCell({ includeEmpty: false }, (cell, colNumber) => {
      const normalizedHeader = normalizeCellValue(cell.value);
      if (normalizedHeader === null) return;

      const baseName = String(normalizedHeader).trim();
      if (!baseName) return;

      const count = (seenNames.get(baseName) ?? 0) + 1;
      seenNames.set(baseName, count);
      const uniqueName = count === 1 ? baseName : `${baseName}_${count}`;

      columns.push({ colNumber, name: uniqueName });
    });

    const sheetObj = {};
    const totalRows = worksheet.rowCount;

    for (const { colNumber, name } of columns) {
      const values = [];
      for (let rowNumber = 2; rowNumber <= totalRows; rowNumber++) {
        const cell = worksheet.getRow(rowNumber).getCell(colNumber);
        values.push(normalizeCellValue(cell.value));
      }

      while (values.length > 0 && values[values.length - 1] === null) {
        values.pop();
      }

      sheetObj[name] = values;
    }

    result[worksheet.name] = sheetObj;
  }

  await writeFile(outputPath, `${JSON.stringify(result, null, 2)}\n`, 'utf-8');
  return result;
}

const data = await importExcelToNestedJson(INPUT_XLSX, OUTPUT_JSON);
console.log(`Exported ${Object.keys(data).length} sheets to ${OUTPUT_JSON}`);
