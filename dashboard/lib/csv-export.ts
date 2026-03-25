/**
 * CSV Export utility — RFC 4180 compliant.
 *
 * Pure JavaScript implementation; no external libraries required.
 */

/**
 * Escape a single cell value according to RFC 4180:
 *  - If the value contains a comma, double-quote, or newline it must be
 *    enclosed in double-quotes.
 *  - Any double-quote characters inside the value are escaped by doubling
 *    them ("").
 */
function escapeCSVValue(value: unknown): string {
  const str = value === null || value === undefined ? "" : String(value);
  if (str.includes(",") || str.includes('"') || str.includes("\n") || str.includes("\r")) {
    return `"${str.replace(/"/g, '""')}"`;
  }
  return str;
}

/**
 * Convert an array of objects to a CSV string.
 * Headers are derived from the keys of the first object.
 */
function toCSVString(data: Record<string, unknown>[]): string {
  if (data.length === 0) return "";

  const headers = Object.keys(data[0]);
  const headerRow = headers.map(escapeCSVValue).join(",");

  const bodyRows = data.map((row) =>
    headers.map((key) => escapeCSVValue(row[key])).join(",")
  );

  return [headerRow, ...bodyRows].join("\r\n");
}

/**
 * Export an array of objects as a CSV file download in the browser.
 *
 * @param data     - Array of flat objects to export. Headers are taken from the
 *                   keys of the first object.
 * @param filename - The filename for the downloaded file (should end in .csv).
 */
export function exportToCSV(
  data: Record<string, unknown>[],
  filename: string
): void {
  const csv = toCSVString(data);
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
  const url = URL.createObjectURL(blob);

  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  link.style.display = "none";
  document.body.appendChild(link);
  link.click();

  // Clean up
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}
