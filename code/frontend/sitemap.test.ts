// @vitest-environment node
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { parseInserts, publicPaths, recordPaths } from "./vite.config";

// Run 334be287's sitemap listed /admin/sign-in, /bag and /checkout and none of
// the eighteen bouquets a florist is searched for. The record pages come from
// the pattern's example; the private pages stay out.
describe("the sitemap", () => {
  const dir = mkdtempSync(join(tmpdir(), "sitemap-"));
  const data = join(dir, "data");
  mkdirSync(data);
  writeFileSync(join(data, "products.json"), JSON.stringify([
    { id: "blush-rose", name: "Blush Rose" },
    { id: "red-rose", name: "Red Rose" },
    { id: "old-one", name: "Gone", status: "archived" },
  ]));
  writeFileSync(join(data, "orders.json"), JSON.stringify([{ id: "cm-1041" }]));
  writeFileSync(join(data, "schema.json"), "{}");
  const pages = join(dir, "pages.json");
  writeFileSync(pages, JSON.stringify({ pages: [
    { path: "/" }, { path: "/shop" }, { path: "/shop/:id", example: "/shop/blush-rose" },
    { path: "/order/:id", example: "/order/cm-1041" }, { path: "/bag" }, { path: "/checkout" },
    { path: "/sign-in" }, { path: "/account", auth: true }, { path: "/admin/sign-in" }, { path: "/admin/products" },
    { path: "/about" }, { path: "/promo", sitemap: false },
  ] }));

  it("lists every record's own page and no private page", () => {
    expect(publicPaths(data, pages, "none")).toEqual(["/", "/about", "/shop", "/shop/blush-rose", "/shop/red-rose"]);
  });

  it("reads the copy an image build is handed when the repository's list is out of reach", () => {
    const missing = join(dir, "no-such", "pages.json");
    expect(publicPaths(data, [missing, pages], "none")).toContain("/shop/red-rose");
  });

  it("lists nothing for a pattern whose example names no record", () => {
    const records = new Map([["products", [{ id: "a" }]]]);
    expect(recordPaths("/shop/:id", "/shop/nothing-here", records)).toEqual([]);
    expect(recordPaths("/shop/:id", undefined, records)).toEqual([]);
    expect(recordPaths("/a/:x/:y", "/a/b/c", records)).toEqual([]);
  });

  it("encodes a record's value into its path", () => {
    const records = new Map([["posts", [{ slug: "hoa hồng" }]]]);
    expect(recordPaths("/blog/:slug", "/blog/hoa%20h%E1%BB%93ng", records)).toEqual(["/blog/hoa%20h%E1%BB%93ng"]);
  });

  // Mây Spa: the data story moved every record into a seed migration and
  // deleted src/data, and the sitemap lost all eight treatments.
  it("finds the records in the seed migrations once src/data is gone", () => {
    const seed = join(dir, "migrations");
    mkdirSync(seed);
    writeFileSync(join(seed, "0001_seed.up.sql"), `
INSERT INTO categories (id, name) VALUES ('face', 'Face');
INSERT INTO treatments (id, name, category_id, price, status, steps, fact) VALUES
  ('essential-facial', 'Essential facial', 'face', 380000, 'live', ARRAY['a', 'b'], 'It''s calm, (really)'),
  ('acne-treatment', 'Acne treatment', 'face', 480000, 'live', '["x"]'::jsonb, NULL),
  ('old-wrap', 'Old wrap', 'face', 1, 'draft', ARRAY[]::text[], 'gone')
ON CONFLICT (id) DO NOTHING;`);
    writeFileSync(join(seed, "0001_seed.down.sql"), "INSERT INTO treatments (id) VALUES ('never-listed');");
    const empty = join(dir, "empty-data");
    mkdirSync(empty);
    const list = join(dir, "spa-pages.json");
    writeFileSync(list, JSON.stringify([{ path: "/" }, { path: "/treatments/:id", example: "/treatments/essential-facial" }]));
    expect(publicPaths(empty, list, "none", [seed])).toEqual(["/", "/treatments/acne-treatment", "/treatments/essential-facial"]);
    expect(parseInserts("INSERT INTO t (a, b) VALUES ('x', 'y''s');").get("t")).toEqual([{ a: "x", b: "y's" }]);
  });
});
