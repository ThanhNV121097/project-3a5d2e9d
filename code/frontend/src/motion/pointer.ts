import { atLeastLively, hasPointer, type Movement } from "./level";

/**
 * Two more things the pointer does, each found by an attribute:
 *
 *   [data-lens]  a frame whose picture is looked INTO: under the pointer it
 *                is drawn at twice its size, about the point the pointer is
 *                on. <ProductGallery> carries it, so every thing's own page
 *                has it.
 *   [data-drag]  a row that scrolls sideways and can be THROWN: dragged with
 *                the pointer, it carries on and slows. A drag is not a click,
 *                so letting go over a card does not open it.
 *
 * Both need a fine pointer, a finger already pinches and swipes, and the lens
 * a site at least lively.
 */
type Undo = () => void;

export function lenses(root: ParentNode, m: Movement): Undo {
  if (!atLeastLively(m) || !hasPointer()) return () => undefined;
  const undo: Undo[] = [];
  root.querySelectorAll<HTMLElement>("[data-lens]").forEach((frame) => {
    const subject = () => frame.querySelector<HTMLElement>("img");
    const move = (ev: PointerEvent) => {
      const img = subject();
      if (!img) return;
      const r = frame.getBoundingClientRect();
      img.style.transformOrigin = `${(((ev.clientX - r.left) / r.width) * 100).toFixed(1)}% ${(((ev.clientY - r.top) / r.height) * 100).toFixed(1)}%`;
      img.style.transform = "scale(2)";
      frame.dataset.motion = "lens";
    };
    const rest = () => {
      const img = subject();
      if (img) img.style.transform = "";
    };
    frame.style.cursor = "zoom-in";
    frame.addEventListener("pointermove", move);
    frame.addEventListener("pointerleave", rest);
    undo.push(() => { frame.removeEventListener("pointermove", move); frame.removeEventListener("pointerleave", rest); rest(); frame.style.cursor = ""; });
  });
  return () => undo.forEach((u) => u());
}

/**
 * Rows that can be dragged. Asked of the root and not of each row, because a
 * row of records is drawn when the records arrive, after the page has started.
 * At every level and for a visitor who asked for less motion: with a mouse and
 * no bar to pull, this is how the end of the row is reached. Only the glide
 * after letting go is movement, and it is lively's.
 */
export function dragging(root: Document, m: Movement): Undo {
  if (!hasPointer()) return () => undefined;
  let row: HTMLElement | null = null;
  let from = 0, start = 0, last = 0, speed = 0, moved = false, frame = 0;
  const rowAt = (ev: Event) => (ev.target instanceof Element ? ev.target.closest<HTMLElement>("[data-drag]") : null);
  const glide = (el: HTMLElement) => {
    el.scrollLeft -= speed;
    speed *= 0.94;
    frame = Math.abs(speed) > 0.4 ? requestAnimationFrame(() => glide(el)) : 0;
    if (!frame) el.style.scrollSnapType = "";
  };
  const down = (ev: PointerEvent) => {
    moved = false;
    if (ev.button !== 0 || ev.pointerType === "touch") return;
    const el = rowAt(ev);
    if (!el || el.scrollWidth <= el.clientWidth) return;
    if (frame) cancelAnimationFrame(frame);
    row = el; from = ev.clientX; start = el.scrollLeft; last = ev.clientX; speed = 0;
  };
  const move = (ev: PointerEvent) => {
    if (!row) return;
    if (Math.abs(ev.clientX - from) > 6) moved = true;
    if (!moved) return;
    row.style.scrollSnapType = "none";
    row.scrollLeft = start - (ev.clientX - from);
    speed = ev.clientX - last;
    last = ev.clientX;
    row.dataset.motion = "drag";
  };
  const up = () => {
    const el = row;
    row = null;
    if (!el || !moved) return;
    if (atLeastLively(m)) frame = requestAnimationFrame(() => glide(el));
    else el.style.scrollSnapType = "";
  };
  // The click that ends a drag belongs to the drag.
  const click = (ev: MouseEvent) => {
    if (moved && rowAt(ev)) { ev.preventDefault(); ev.stopPropagation(); }
    moved = false;
  };
  // A link or a picture pressed and pulled is the browser's own drag, which
  // ends this one before it starts.
  const native = (ev: DragEvent) => { if (row && rowAt(ev)) ev.preventDefault(); };
  root.addEventListener("pointerdown", down);
  window.addEventListener("pointermove", move);
  window.addEventListener("pointerup", up);
  root.addEventListener("click", click, true);
  root.addEventListener("dragstart", native);
  return () => {
    root.removeEventListener("pointerdown", down);
    window.removeEventListener("pointermove", move);
    window.removeEventListener("pointerup", up);
    root.removeEventListener("click", click, true);
    root.removeEventListener("dragstart", native);
    if (frame) cancelAnimationFrame(frame);
  };
}
