import { describe, expect, it, afterEach } from "vitest";
import { render } from "@testing-library/react";
import { MemoryRouter, Link, Route, Routes } from "react-router-dom";
import { act } from "react";
import { defaultSort, limitOf, missing, type FieldSpec } from "../components/admin/fields";
import { saveRow } from "../components/admin/store";
import { collections, schema, setCollection } from "../data";
import { focusFirstInvalid, MAX_LENGTH } from "../lib/forms";
import ScrollToTop from "../lib/scroll";

// What keeps a record that is longer, newer or wronger than the design's
// examples from breaking the screens: a cap on what can be typed, the list
// opening at what changed last, and a page that opens at its top.

describe("how long a typed value may be", () => {
  const name: FieldSpec = { key: "name", label: "Name", type: "text" };

  it("is the schema's max, else the type's own", () => {
    expect(limitOf({ ...name, max: 60 })).toBe(60);
    expect(limitOf(name)).toBe(MAX_LENGTH.text);
    expect(limitOf({ key: "price", label: "Price", type: "price" })).toBe(0);
  });

  it("refuses a save past it, naming the limit", () => {
    const bad = missing([{ ...name, max: 5 }], { name: "Lá Chanh" });
    expect(bad.name).toBe("Name is at most 5 characters");
    expect(missing([{ ...name, max: 8 }], { name: "Lá Chanh" })).toEqual({});
  });
});

describe("the record changed last", () => {
  afterEach(() => { delete schema.collections.things; });

  it("is where a management list opens, when the collection keeps when", () => {
    schema.collections.things = { fields: [{ key: "name", type: "text" }, { key: "updated_at", type: "text" }] };
    expect(defaultSort("things")).toBe("-updated_at");
    expect(defaultSort("nothing-kept")).toBe("");
  });

  it("is stamped by a save", async () => {
    setCollection("things", [{ id: "a", name: "A" }]);
    await saveRow("things", { id: "a", name: "A, edited" });
    const added = await saveRow("things", { id: "", name: "B" });
    const [a, b] = collections().things;
    expect(typeof a.updated_at).toBe("string");
    expect(b.created_at).toBe(b.updated_at);
    expect(added.updated_at).toBeTruthy();
  });
});

describe("a refused form", () => {
  it("brings its first marked field into view with the cursor in it", () => {
    document.body.innerHTML = `<form><div><input id="ok"></div><div data-invalid="true"><input id="bad"></div></form>`;
    Element.prototype.scrollIntoView = () => undefined;
    expect(focusFirstInvalid(document.querySelector("form"))).toBe(true);
    expect(document.activeElement?.id).toBe("bad");
  });
});

describe("a new page", () => {
  it("opens at its top, and a change of the query alone keeps the place", () => {
    const moves: number[] = [];
    window.scrollTo = ((_x: number, y: number) => { moves.push(y); }) as typeof window.scrollTo;
    const { getByText } = render(
      <MemoryRouter initialEntries={["/shop"]}>
        <ScrollToTop />
        <Routes>
          <Route path="/shop" element={<><Link to="/shop?page=2">next</Link><Link to="/shop/one">one</Link></>} />
          <Route path="/shop/one" element={<p>one</p>} />
        </Routes>
      </MemoryRouter>,
    );
    moves.length = 0;
    act(() => { getByText("next").click(); });
    expect(moves).toEqual([]);
    act(() => { getByText("one").click(); });
    expect(moves).toEqual([0]);
  });
});

describe("a field the owner reads and does not type", () => {
  it("is drawn as its words, never as a box to retype", async () => {
    const { Form } = await import("../components/admin/Form");
    const fields: FieldSpec[] = [
      { key: "placed_at", label: "Placed", type: "datetime", readonly: true },
      { key: "total", label: "Total", type: "price", readonly: true },
    ];
    const { container, getByText } = render(
      <Form fields={fields} values={{ placed_at: "2026-12-15T07:21:53+07:00", total: 820000 }} onChange={() => {}} />,
    );
    expect(container.querySelectorAll("input, textarea")).toHaveLength(0);
    expect(container.querySelectorAll("[data-readonly]")).toHaveLength(2);
    expect(getByText("Placed")).toBeTruthy();
    expect(container.textContent).not.toContain("T07:21:53");
  });
});
