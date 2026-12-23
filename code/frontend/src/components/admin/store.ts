/**
 * What the management area's screens call to change a record. Each is a
 * name for the write in src/data/index.ts, which is the one place a write
 * happens: in the design the in-memory store, once the site has a backend the
 * API — so these screens never change when the data moves into a database.
 */
import { deleteRecord, newId, saveRecord, type Row } from "../../data";

export { newId };

/** Adds or replaces a record; a list then opens with it at the top (defaultSort). */
export function saveRow(collection: string, row: Row): Promise<Row> {
  return saveRecord(collection, row);
}

export function deleteRow(collection: string, id: string): Promise<void> {
  return deleteRecord(collection, id);
}

/** A failed write, said in words a person can act on. */
export function writeError(err: unknown): string {
  const why = err instanceof Error && err.message ? ` (${err.message})` : "";
  return `It was not saved${why}. Nothing was changed; try again.`;
}
