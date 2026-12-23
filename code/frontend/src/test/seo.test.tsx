import { afterEach, describe, expect, it } from "vitest";
import { render } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { RouteTitle, routeTitle, usePageMeta, useRecordMeta, type RecordMeta } from "../seo";

function Page({ record }: { record: RecordMeta | null }) {
  useRecordMeta(record);
  return null;
}

const ld = () => document.getElementById("record-product-data")?.textContent ?? "";

// A record's own page is titled by the record, not by its route: eighteen
// bouquets that all said "Flowers — Cỏ May" were one page eighteen times to a
// search engine (run 334be287).
describe("useRecordMeta", () => {
  afterEach(() => {
    document.head.innerHTML = "";
    document.title = "";
  });

  it("titles the page by the record and describes it", () => {
    render(<Page record={{ name: "Blush Rose Bouquet", fact: "Round, hand-tied", image: "/images/rose.webp", price: 380000 }} />);
    expect(document.title.startsWith("Blush Rose Bouquet")).toBe(true);
    expect(document.querySelector('meta[name="description"]')?.getAttribute("content")).toBe("Round, hand-tied");
    expect(document.querySelector('meta[property="og:image"]')?.getAttribute("content")).toMatch(/^https?:\/\/.+\/images\/rose\.webp$/);
  });

  it("writes the product's price for a search engine, and nothing for a record with none", () => {
    const { unmount } = render(<Page record={{ name: "Rose", price: 380000 }} />);
    const data = JSON.parse(ld());
    expect(data["@type"]).toBe("Product");
    expect(data.offers.price).toBe(380000);
    expect(data.offers.priceCurrency).toMatch(/^[A-Z]{3}$/);
    unmount();
    expect(ld()).toBe("");
    render(<Page record={{ name: "Our story" }} />);
    expect(ld()).toBe("");
  });

  it("leaves the page alone while the record is loading", () => {
    document.title = "Before";
    render(<Page record={null} />);
    expect(document.title).toBe("Before");
  });

  it("cannot close its own script with the record's words", () => {
    render(<Page record={{ name: "</script><b>x", price: 1 }} />);
    expect(ld()).not.toContain("</script>");
  });
});

// A page that gives no title still has one: the walk reported three tabs
// saying "Site" on run a1fd7e47's first walk, each a page that forgot
// usePageMeta.
describe("RouteTitle", () => {
  afterEach(() => {
    document.title = "";
  });

  it("names a page from its path, and the home page by the site", () => {
    expect(routeTitle("/delivery", "Lửa Nhỏ")).toBe("Delivery — Lửa Nhỏ");
    expect(routeTitle("/shop/jasmine-tea", "Lửa Nhỏ")).toBe("Jasmine tea — Lửa Nhỏ");
    expect(routeTitle("/", "Lửa Nhỏ")).toBe("Lửa Nhỏ");
    expect(routeTitle("/returns-and-refunds/", "")).toBe("Returns and refunds");
    expect(routeTitle("/%E0%A4", "Shop")).toBe("%E0%A4 — Shop");
  });

  it("gives a page that set no title its route's, and never overrides one that did", () => {
    function Untitled() {
      return null;
    }
    function Titled() {
      usePageMeta("pages.__probe__.title");
      return null;
    }
    document.title = "Site";
    const { unmount } = render(
      <MemoryRouter initialEntries={["/delivery"]}>
        <Untitled />
        <RouteTitle />
      </MemoryRouter>,
    );
    expect(document.title).not.toBe("Site");
    expect(document.title.startsWith("Delivery")).toBe(true);
    unmount();

    // A path and a key no site has, so the page's own title (the site's name)
    // and the route's ("Route probe — …") cannot be the same words.
    window.history.pushState({}, "", "/route-probe");
    document.title = "Site";
    render(
      <MemoryRouter initialEntries={["/route-probe"]}>
        <Titled />
        <RouteTitle />
      </MemoryRouter>,
    );
    // The page's own title (the site's name, its key being empty) — never the
    // route's. The site's name is whatever content.json says, which differs
    // between the scaffold and every built look.
    expect(document.title).not.toBe("Site");
    expect(document.title.startsWith("Route probe")).toBe(false);
  });
});
