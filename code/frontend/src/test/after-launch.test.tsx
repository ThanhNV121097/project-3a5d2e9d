import { describe, expect, it } from "vitest";
import { render } from "@testing-library/react";
import AfterLaunch from "../components/AfterLaunch";

// A feature that waits until the site is online is shown in its place and
// cannot be used: nobody pays with a card the site cannot take.
describe("<AfterLaunch>", () => {
  it("shows what is inside, labelled, and lets nobody use it", () => {
    const { container, getByText } = render(
      <AfterLaunch>
        <label>Card <input type="radio" name="pay" value="card" /></label>
        <button type="button">Pay by card</button>
      </AfterLaunch>,
    );
    expect(getByText("Pay by card")).toBeTruthy();
    expect(getByText("Coming soon")).toBeTruthy();
    const wrapper = container.querySelector("[data-after-launch]")!;
    expect(wrapper.getAttribute("aria-disabled")).toBe("true");
    for (const control of container.querySelectorAll("input, button")) {
      expect(control.matches(":disabled")).toBe(true);
    }
    expect(container.querySelector("fieldset")!.hasAttribute("inert")).toBe(true);
  });

  it("takes its own words", () => {
    const { getByText } = render(<AfterLaunch label="Sắp có">x</AfterLaunch>);
    expect(getByText("Sắp có")).toBeTruthy();
  });
});
