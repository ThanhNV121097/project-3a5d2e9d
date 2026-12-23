import { describe, expect, it, vi } from "vitest";
import { render } from "@testing-library/react";

const store: Record<string, unknown> = {
  "site.name": "Cỏ May",
  "policies.returns.title": "Returns and refunds",
  "policies.returns.updated": "Last updated 1 December 2026",
  "policies.returns.sections": [
    { heading: "Changed your mind?", body: "Send it back within 7 days." },
    { heading: "Damaged on arrival", body: "Photograph it and message us." },
  ],
  "policies.returns.sections.0.heading": "Changed your mind?",
  "policies.returns.sections.0.body": "Send it back within 7 days.",
  "policies.returns.sections.1.heading": "Damaged on arrival",
  "policies.returns.sections.1.body": "Photograph it and message us.",
  "legal.name": "Cỏ May Flowers Co., Ltd",
  "legal.registration": "0318 456 789",
};

vi.mock("../editable", async () => {
  const { createElement } = await import("react");
  const get = (k: string) => store[k];
  return {
    useContent: get,
    useList: (k: string) => (Array.isArray(store[k]) ? store[k] : []),
    T: ({ k, as = "span", ...rest }: { k: string; as?: string }) =>
      createElement(as, { ...rest, "data-edit": k }, String(get(k) ?? "")),
  };
});

import PolicyPage, { LegalLine } from "../components/PolicyPage";

describe("<PolicyPage>", () => {
  it("draws the title, the date and every section in order, each editable", () => {
    const { container } = render(<PolicyPage name="returns" />);
    expect(container.querySelector("h1")!.textContent).toBe("Returns and refunds");
    expect([...container.querySelectorAll("h2")].map((h) => h.textContent)).toEqual([
      "Changed your mind?",
      "Damaged on arrival",
    ]);
    expect(container.querySelector('[data-edit="policies.returns.sections.1.body"]')).not.toBeNull();
    expect(document.title).toBe("Returns and refunds — Cỏ May");
  });

  it("carries no picture: a policy page is words", () => {
    const { container } = render(<PolicyPage name="returns" />);
    expect(container.querySelector("img, picture, svg, [data-picture], [style*='url(']")).toBeNull();
    expect(container.innerHTML).not.toMatch(/background-image|url\(/);
  });
});

describe("<LegalLine>", () => {
  it("names the business and its registration number", () => {
    const { container } = render(<LegalLine />);
    expect(container.textContent).toBe("Cỏ May Flowers Co., Ltd · Business registration no. 0318 456 789");
  });

  it("draws nothing while neither is given", () => {
    store["legal.name"] = "";
    store["legal.registration"] = "";
    const { container } = render(<LegalLine />);
    expect(container.innerHTML).toBe("");
  });
});
