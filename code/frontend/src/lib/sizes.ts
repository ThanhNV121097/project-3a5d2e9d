/**
 * A PHONE IS SENT A PICTURE THE SIZE OF A PHONE.
 *
 * The site's photographs are saved at up to 2000px wide, which is right for a
 * hero on a large screen and four times what a card on a phone shows. When the
 * site is built for publishing (the Dockerfile sets VITE_PICTURE_SIZES=1 and
 * runs picture-sizes.sh), every picture under /images/ gets four smaller
 * copies beside it — `<name>.w480.webp`, `.w720.webp`, `.w1080.webp`,
 * `.w1600.webp` — and
 * this is what tells the browser they are there, so it takes the smallest one
 * that is sharp in the box the picture is drawn in. 720 and 1080 are a card
 * or a column on a phone at 2x and 3x, the sizes phones are actually sold at.
 *
 * Nowhere else: a preview, the Studio's canvas and `npm run dev` have no
 * copies, so they are given no srcset and load the picture itself.
 */
export const PICTURE_WIDTHS = [480, 720, 1080, 1600] as const;

/**
 * HOW WIDE EACH PICTURE REALLY IS, written by picture-widths.sh before the
 * published build ({} everywhere else). A copy is never wider than its
 * picture — one narrower than a size is copied at its own size, so the name
 * exists — and a srcset that called that copy "1600w" was a lie the browser
 * believed: on run a1fd7e47 the candle shop's 853px hero was fetched as
 * "w1600", drawn as if sharp, and reported upscaled by the delivery walk. So
 * the srcset names only the copies narrower than the picture, then the
 * picture itself at its own width.
 */
import widthsJSON from "../picture-widths.json";
import heightsJSON from "../picture-heights.json";

const WIDTHS = widthsJSON as Record<string, number>;
// And how tall, beside it (picture-widths.sh writes both): with the two, the
// width a cropped picture is drawn at is known before it is fetched (fitSizes).
const HEIGHTS = heightsJSON as Record<string, number>;

const SIZED = /^(\/images\/.+)\.(?:webp|jpe?g|png)$/i;

/** True where the copies exist: a site built for publishing, outside the Studio. */
export function picturesSized(): boolean {
  if (import.meta.env.VITE_PICTURE_SIZES !== "1") return false;
  if (typeof window !== "undefined" && new URLSearchParams(window.location.search).has("canvas")) return false;
  return true;
}

/** The srcset for one of the site's own pictures, or undefined for anything
 *  else (a picture on another host, an uploaded one, a data: URL, an SVG). */
export function srcSetFor(src: string | null | undefined): string | undefined {
  if (!src || !picturesSized()) return undefined;
  const m = SIZED.exec(src);
  if (!m) return undefined;
  // A picture the build did not measure is loaded as itself.
  const own = WIDTHS[src];
  if (!own || own <= 0) return undefined;
  const copies = PICTURE_WIDTHS.filter((w) => w < own).map((w) => `${m[1]}.w${w}.webp ${w}w`);
  return [...copies, `${src} ${own}w`].join(", ");
}

/**
 * A photograph that FILLS its frame by being cropped (object-fit: cover) is
 * drawn wider than its frame whenever the frame is taller, in proportion,
 * than the picture — a 3:2 photograph in a square is drawn at 1.5× the
 * square's width. `sizes` can only say the frame's width, so the browser took
 * a copy for the frame and stretched it: the candle shop's story page drew a
 * 720px copy across 1,071px. Once the picture has loaded and its frame can be
 * measured, `sizes` is set to the width it is really drawn at, and the
 * browser takes the copy for that.
 *
 * Give it to `ref` AND to onLoad. On the ref it runs as the picture is put on
 * the page — before the browser chooses a copy, which waits for the task to
 * end — from the size the build measured. Only on onLoad, every cropped
 * picture was fetched twice, the frame's copy and then the wider one: Mây
 * Spa's phone home page fetched its hero banner as w720 and again as w1080,
 * and its largest paint waited for the second (3.5 s on slow 4G). onLoad stays
 * for a picture the build did not measure.
 */
export function fitSizes(img: HTMLImageElement | null): void {
  if (!img || !img.srcset || typeof window === "undefined") return;
  if (window.getComputedStyle(img).objectFit !== "cover") return;
  const box = img.getBoundingClientRect();
  const src = img.getAttribute("src") ?? "";
  // Loaded, the file says its size; not yet, the build's measurement does.
  const w = img.naturalWidth || WIDTHS[src] || 0, h = img.naturalHeight || HEIGHTS[src] || 0;
  if (!box.width || !box.height || !w || !h) return;
  const drawn = Math.ceil(Math.max(box.width, (box.height * w) / h));
  if (drawn <= box.width * 1.05) return;
  const want = `${drawn}px`;
  if (img.sizes !== want) img.sizes = want;
}

/** How wide a picture is drawn, for `sizes`. A lazy picture lets the browser
 *  measure its box ("auto"); the list after it is for one that cannot. */
export function sizesFor(lazy: boolean, wide = "100vw"): string {
  return lazy ? `auto, ${wide}` : wide;
}

/**
 * A photograph drawn as an inline background, sized for this screen:
 * `style={{ backgroundImage: backgroundImage(src) }}`. The stylesheet's own
 * backgrounds are sized at build time (build/sized-backgrounds.ts); an inline
 * one is not in the stylesheet, so it is chosen here, from the screen's width
 * and density — the smallest copy as wide as the screen in device pixels.
 * Never image-set() inline: a browser without it would draw no picture.
 */
export function backgroundImage(src: string | null | undefined): string {
  if (!src) return "none";
  const plain = `url("${src.replace(/"/g, "%22")}")`;
  if (!srcSetFor(src) || typeof window === "undefined") return plain;
  const need = window.innerWidth * (window.devicePixelRatio || 1);
  const own = WIDTHS[src] ?? 0;
  const w = PICTURE_WIDTHS.find((x) => x >= need && x < own);
  if (!w) return plain;
  return `url("${src.replace(/\.(?:webp|jpe?g|png)$/i, "")}.w${w}.webp")`;
}
