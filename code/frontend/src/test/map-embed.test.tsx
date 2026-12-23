import { describe, expect, it, vi } from "vitest";
import { render } from "@testing-library/react";

vi.mock("../editable", () => ({
  useContent: (key: string) =>
    ({ "contact.address": "36 Hàng Bông, Hoàn Kiếm, Hà Nội", "site.name": "Trà Mộc" })[key],
}));

import MapEmbed from "../components/MapEmbed";

// The map asks for the street address alone: with the business's name in the
// query Google pinned other businesses of that name (run 5eb5dd01).
describe("<MapEmbed>", () => {
  it("asks for the address alone, at street zoom", () => {
    const { container } = render(<MapEmbed />);
    const src = container.querySelector("iframe")!.getAttribute("src")!;
    const q = decodeURIComponent(new URL(src).searchParams.get("q")!);
    expect(q).toBe("36 Hàng Bông, Hoàn Kiếm, Hà Nội");
    expect(src).not.toContain(encodeURIComponent("Trà Mộc"));
    expect(new URL(src).searchParams.get("z")).toBe("17");
  });

  it("waits below the first screen and loads at once when asked", () => {
    const lazy = render(<MapEmbed />).container.querySelector("iframe")!;
    expect(lazy.getAttribute("loading")).toBe("lazy");
    const eager = render(<MapEmbed loading="eager" />).container.querySelector("iframe")!;
    expect(eager.getAttribute("loading")).toBe("eager");
  });
});
