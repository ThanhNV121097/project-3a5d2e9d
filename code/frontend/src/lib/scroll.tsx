import { useLayoutEffect, useRef } from "react";
import { useLocation, useNavigationType } from "react-router-dom";
import { jumpTo } from "../motion/engine";

/**
 * A new page opens at its top. The router keeps the window where it was, so
 * a product clicked at the foot of a catalogue opened half way down its own
 * page. A link to `#part` goes to that part; Back and Forward are left to the
 * browser; a change of the query alone (a filter, a page of results) keeps
 * the reader where they are.
 */
export default function ScrollToTop() {
  const { pathname, hash } = useLocation();
  const nav = useNavigationType();
  const kind = useRef(nav);
  kind.current = nav;
  useLayoutEffect(() => {
    if (kind.current === "POP") return;
    const part = hash ? document.getElementById(decodeURIComponent(hash.slice(1))) : null;
    if (part) part.scrollIntoView();
    else jumpTo(0);
  }, [pathname, hash]);
  return null;
}
