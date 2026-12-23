import { describe, expect, it } from "vitest";
import { held, track } from "../lib/first-data";

describe("the first load", () => {
  it("is not held under a test runner, and a tracked request passes through", async () => {
    expect(held()).toBe(false);
    expect(document.documentElement.hasAttribute("data-loading")).toBe(false);
    await expect(track(Promise.resolve(7))).resolves.toBe(7);
  });
});
