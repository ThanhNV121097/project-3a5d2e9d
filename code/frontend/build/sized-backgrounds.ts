/**
 * Phone-sized copies of CSS background pictures, applied to the built
 * stylesheet when the copies are made (VITE_PICTURE_SIZES=1).
 *
 * This site draws every photograph as a <Picture> or <ProductImage> element,
 * which carry their own srcset, and uses no `background-image: url(...)` of
 * its own, so there is nothing in the stylesheet to rewrite.
 */
export function sizedBackgrounds(css: string): string {
  return css;
}
