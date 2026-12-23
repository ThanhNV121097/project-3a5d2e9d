import { describe, expect, it } from "vitest";
import { iconFor } from "../components/Icon";

// Whatever can carry an icon carries one, read off its words (the owner's rule
// of 2026-12-09). DashboardLayout's menu and the management area's Button
// both lean on this; a wrong guess is worse than none.
describe("iconFor", () => {
  it("reads a control's icon off its words", () => {
    expect(iconFor("Save changes")).toBe("save");
    expect(iconFor("Export")).toBe("download");
    expect(iconFor("Delete")).toBe("remove");
    expect(iconFor("Call us")).toBe("phone");
    expect(iconFor("Get directions")).toBe("directions");
  });

  it("names the management area's sections", () => {
    expect(iconFor("Overview")).toBe("dashboard");
    expect(iconFor("Orders")).toBe("orders");
    expect(iconFor("Products")).toBe("package");
    expect(iconFor("Departments")).toBe("folder");
    expect(iconFor("Customers")).toBe("people");
    expect(iconFor("Settings")).toBe("cog");
  });

  it("lets the first word that means something win", () => {
    expect(iconFor("Add product")).toBe("plus");
    expect(iconFor("New booking")).toBe("plus");
  });

  it("reads two words that are one meaning", () => {
    expect(iconFor("Sign out")).toBe("logout");
    expect(iconFor("Log in")).toBe("login");
    expect(iconFor("Sign in to order")).toBe("login");
  });

  it("guesses nothing it cannot read", () => {
    expect(iconFor("Our story")).toBeUndefined();
    expect(iconFor("Menu")).toBeUndefined();
    expect(iconFor("Blogger")).toBeUndefined();
  });
});
