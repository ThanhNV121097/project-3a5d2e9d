import React from "react";
import ReactDOM from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import App from "./App";
import "./index.css";
import { installEditor } from "./editable";
import { PageViews } from "./site";
import ScrollToTop from "./lib/scroll";
import { firstRendered } from "./lib/first-data";
import { RouteTitle } from "./seo";

installEditor();

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <BrowserRouter>
      <ScrollToTop />
      <App />
      {/* After <App />: its effect runs after every page's own, and a
          page that named itself keeps its name (src/seo.ts). */}
      <RouteTitle />
      <PageViews />
    </BrowserRouter>
  </React.StrictMode>,
);
// The page's content waits for its records on the first load
// (src/lib/first-data.ts); one that asked for none is shown now.
firstRendered();
