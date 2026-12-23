/**
 * NOTHING MOVES WHEN THE RECORDS LAND.
 *
 * On the published site the records come from the API after the page is
 * drawn. Whatever the page drew in the meantime — a hero, the heading of a
 * band whose cards have not come, the band after it — is pushed down when
 * they arrive, under the visitor's thumb. Measured with the records a second
 * late (the walk's slow-data mode): every one of the nine built looks moved,
 * home pages by 0.2–0.7 of a layout-shift score where 0.1 is "good", because
 * a band of records is drawn only once there are records in it.
 *
 * So on the FIRST load the page's own content (<main>) waits, hidden, until
 * the records it asked for have arrived — at most FIRST_DATA_MAX_MS — and
 * then appears whole; the header and the footer are drawn at once. Content
 * that appears is not a shift; content that moves is. After the first load
 * this does nothing: a later page is reached by a click, and a shift within
 * half a second of a click is the visitor's own.
 *
 * Every request a hook makes goes through track(); src/data/index.ts does it,
 * and so must the version of that file the data story writes.
 */
import { useSyncExternalStore } from "react";

export const FIRST_DATA_MAX_MS = 1500;

let pending = 0;
let holding = false;
let timer = 0;

function root(): HTMLElement | null {
  return typeof document === "undefined" ? null : document.documentElement;
}

const lifted = new Set<() => void>();

// The lazy pictures' second wait (useFirstDataLifted, below): true once the
// pictures in the first screen have loaded, or FIRST_SCREEN_MAX_MS after the
// hold ended. True from the start when the first load was never held.
let screenLoaded = true;

export const FIRST_SCREEN_MAX_MS = 3000;

function screenDone() {
  if (screenLoaded) return;
  screenLoaded = true;
  for (const cb of [...lifted]) cb();
}

function inFirstScreen(img: HTMLImageElement): boolean {
  const r = img.getBoundingClientRect();
  return r.width > 0 && r.height > 0 && r.bottom > 0 && r.top < window.innerHeight;
}

// Asked on the frame after the page is shown, when it is laid out with its
// records: every picture that is not lazy and stands in the first screen —
// the hero, the cards beside it, the logo — and has not finished.
function awaitFirstScreen() {
  window.requestAnimationFrame(() => {
    const waiting = [...document.querySelectorAll("img")].filter(
      (img) => img.loading !== "lazy" && !img.complete && inFirstScreen(img),
    );
    if (waiting.length === 0) return screenDone();
    let left = waiting.length;
    const one = () => {
      left -= 1;
      if (left === 0) screenDone();
    };
    for (const img of waiting) {
      img.addEventListener("load", one, { once: true });
      img.addEventListener("error", one, { once: true });
    }
    window.setTimeout(screenDone, FIRST_SCREEN_MAX_MS);
  });
}

function lift() {
  holding = false;
  window.clearTimeout(timer);
  root()?.removeAttribute("data-loading");
  for (const cb of [...lifted]) cb();
  if (!screenLoaded) awaitFirstScreen();
}

// Lifted a moment after the last request ends, so the page has drawn what
// that request brought before it is shown.
function settle() {
  if (!holding) return;
  window.setTimeout(() => {
    if (holding && pending === 0) lift();
  }, 30);
}

/** Hide the page's content until its records are in. Called when this
 *  module is first imported — before any hook can start a request, since
 *  src/data/index.ts imports it — and not in the Studio's canvas, which draws
 *  the page still, or under a test runner. */
export function holdUntilData() {
  const el = root();
  if (!el || holding || import.meta.env.MODE === "test") return;
  if (new URLSearchParams(window.location.search).has("canvas")) return;
  holding = true;
  screenLoaded = false;
  el.setAttribute("data-loading", "");
  timer = window.setTimeout(lift, FIRST_DATA_MAX_MS);
}

holdUntilData();

/** After the first render (main.tsx): a page that asked for nothing is shown.
 *  Asked after the first frame, by when React has committed the page and run
 *  the effects that start its requests — checked straight after render(), a
 *  page whose effects had not run yet was shown empty on a slow phone. */
export function firstRendered() {
  if (typeof window === "undefined" || !holding) return;
  window.requestAnimationFrame(() => window.setTimeout(settle, 0));
}

/** Wraps a request a data hook makes. While the first load is held, the page
 *  stays hidden until every such request has ended, answered or not. */
export function track<T>(request: Promise<T>): Promise<T> {
  if (!holding) return request;
  pending += 1;
  const done = () => {
    pending -= 1;
    if (pending === 0) settle();
  };
  request.then(done, done);
  return request;
}

/**
 * A LAZY PICTURE WAITS FOR THE HOLD TO END.
 *
 * While the first load is held <main> is as short as a page with no records
 * yet, so every picture the page will later push far down sits inside the
 * browser's lazy-load distance (1,250–2,500px, more on a slow network) — and
 * is fetched. Measured on Sen Trắng Spa's home page on a slow phone: six
 * lazy pictures 1,800–6,200px down were fetched before the hero, which was
 * the page's largest paint and arrived last, at 6.1 s. So a lazy picture
 * asks for its file only once the page is laid out with its records; an
 * eager one (the hero) never waits.
 *
 * AND THEN FOR THE FIRST SCREEN'S PICTURES. Laid out, the page still has
 * lazy pictures inside the browser's distance — on a slow network Chrome
 * fetches 2,500px ahead, four phone screens — and every one of them shares
 * the line with the hero. Measured on the same site rebuilt with the hold
 * above: the hero was asked for at 2.2 s and took 2.3 s to arrive for 126 KB,
 * beside three pictures from further down the page. So a lazy picture also
 * waits until the pictures in view as the page opens have loaded (at most
 * FIRST_SCREEN_MAX_MS after the hold ends). Only on the first load: a page
 * reached by a click is never held, and nothing here waits on it.
 */
export function useFirstDataLifted(): boolean {
  return useSyncExternalStore(
    (cb) => {
      lifted.add(cb);
      return () => lifted.delete(cb);
    },
    () => !holding && screenLoaded,
    () => true,
  );
}

/** True while the first load is held (for tests). */
export function held(): boolean {
  return holding;
}
