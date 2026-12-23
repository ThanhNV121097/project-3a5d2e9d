import { afterEach, describe, expect, it, vi } from "vitest";
import { LONG_WORD, schema, stretched } from "../data";

describe("the walk's long-data pass", () => {
  afterEach(() => { delete schema.collections.things; });

  it("makes every text a record shows as long as its field allows, with a word no line can hold", () => {
    schema.collections.things = { fields: [
      { key: "name", type: "text", max: 80 },
      { key: "story", type: "longtext" },
      { key: "status", type: "text", options: ["live", "draft"] },
      { key: "image", type: "text" },
      { key: "swatch", type: "text", hidden: true },
      { key: "updated_at", type: "text" },
    ] };
    const [row] = stretched({ things: [{ id: "a", name: "Lá Chanh", story: "Poured by hand.", status: "live",
      image: "/images/a.jpg", swatch: "var(--tint-1)", updated_at: "2026-12-01" }] }).things;
    expect(String(row.name)).toHaveLength(80);
    expect(String(row.name)).toContain(LONG_WORD);
    expect(String(row.story)).toHaveLength(600);
    expect(row).toMatchObject({ status: "live", image: "/images/a.jpg", swatch: "var(--tint-1)", updated_at: "2026-12-01" });
  });

  // The mode is read as the module loads. Its first version read a const
  // above the line that declares it, so the site threw on start in exactly
  // the mode meant to test it — and every walk of it read clean.
  it("starts with the mode on", async () => {
    vi.stubGlobal("localStorage", { getItem: (k: string) => (k === "agentteam:long-data" ? "1" : null) });
    vi.resetModules();
    try {
      await expect(import("../data")).resolves.toHaveProperty("collections");
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
