import { afterEach, describe, expect, it, vi } from "vitest";
import { fitSizes, sizesFor, srcSetFor } from "../lib/sizes";

// What picture-widths.sh would have written for these pictures.
vi.mock("../picture-widths.json", () => ({
  default: { "/images/products/rose.webp": 2000, "/images/hero.JPG": 1200, "/images/small.webp": 853, "/images/banner.webp": 1500 },
}));
vi.mock("../picture-heights.json", () => ({ default: { "/images/banner.webp": 1000 } }));

describe("pictures sized for a phone", () => {
  afterEach(() => vi.unstubAllEnvs());

  it("promises no copies where none were made", () => {
    vi.stubEnv("VITE_PICTURE_SIZES", "");
    expect(srcSetFor("/images/products/rose.webp")).toBeUndefined();
  });

  it("names the four copies of one of the site's own pictures, then the picture", () => {
    vi.stubEnv("VITE_PICTURE_SIZES", "1");
    expect(srcSetFor("/images/products/rose.webp")).toBe(
      "/images/products/rose.w480.webp 480w, /images/products/rose.w720.webp 720w, /images/products/rose.w1080.webp 1080w, /images/products/rose.w1600.webp 1600w, /images/products/rose.webp 2000w",
    );
    expect(srcSetFor("/images/hero.JPG")).toContain("/images/hero.w1080.webp 1080w");
  });

  it("never calls a copy wider than its picture", () => {
    // Run a1fd7e47: an 853px hero listed as "w1600" was drawn as if sharp.
    vi.stubEnv("VITE_PICTURE_SIZES", "1");
    expect(srcSetFor("/images/small.webp")).toBe(
      "/images/small.w480.webp 480w, /images/small.w720.webp 720w, /images/small.webp 853w",
    );
  });

  it("loads a picture the build did not measure as itself", () => {
    vi.stubEnv("VITE_PICTURE_SIZES", "1");
    expect(srcSetFor("/images/unmeasured.webp")).toBeUndefined();
  });

  it("asks for the width a cropped picture is really drawn at", () => {
    const img = document.createElement("img");
    img.srcset = "/images/a.w720.webp 720w, /images/a.webp 1600w";
    img.style.objectFit = "cover";
    document.body.appendChild(img);
    Object.defineProperty(img, "naturalWidth", { value: 1500 });
    Object.defineProperty(img, "naturalHeight", { value: 1000 });
    img.getBoundingClientRect = () => ({ width: 720, height: 750 }) as DOMRect;
    fitSizes(img);
    expect(img.sizes).toBe("1125px"); // 750 tall × 3:2
    img.remove();
  });

  it("knows that width before the picture is fetched, from the build's measurement", () => {
    // Mây Spa: sized only once loaded, its hero banner was fetched twice and
    // the phone's largest paint waited for the second.
    const img = document.createElement("img");
    img.setAttribute("src", "/images/banner.webp");
    img.srcset = "/images/banner.w720.webp 720w, /images/banner.webp 1500w";
    img.style.objectFit = "cover";
    document.body.appendChild(img);
    img.getBoundingClientRect = () => ({ width: 390, height: 600 }) as DOMRect;
    fitSizes(img); // as the ref: naturalWidth is still 0
    expect(img.sizes).toBe("900px"); // 600 tall × 3:2
    fitSizes(null); // React calls a ref with null as the picture leaves
    img.remove();
  });

  it("leaves alone what picture-sizes.sh never sees", () => {
    vi.stubEnv("VITE_PICTURE_SIZES", "1");
    for (const src of ["https://cdn.example.com/a.webp", "/api/v1/files/ab.webp", "/images/logo.svg", "data:image/png;base64,AA", "/images/a.webp?v=2", ""]) {
      expect(srcSetFor(src)).toBeUndefined();
    }
  });

  it("lets a lazy picture measure its own box", () => {
    expect(sizesFor(true, "50vw")).toBe("auto, 50vw");
    expect(sizesFor(false, "50vw")).toBe("50vw");
  });
});
