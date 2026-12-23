import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

// The test runner the shipped CI already asks for.
//
// package.json's `test` script was `echo "no tests yet"` and there was no
// runner installed, so CI's `npm test --if-present` found a script, ran it,
// printed a sentence and went green. Every test claim in the pipeline rested
// on that: a reviewer told to "run focused tests" had no tool that could, and
// the verification role records `verified_by = "static"` — read, not run.
//
// `--passWithNoTests` is deliberate: failing a project for having no tests
// yet would paint every new repository red before anybody had written one,
// which is the trap this repository's CI comments describe three times over.
// The design owes tests of what the site works out all the same — open_pr's
// site-tests gate asks for them (tooling/site_policies.go) — and a test
// somebody WRITES runs, in CI and in run_tests, as evidence instead of prose.
//
// sitemap.test.ts (vite.config.ts's sitemap) sits beside the file it tests and outside src/ on
// purpose: `npm run build` typechecks src/ with no Node types, and a test in
// src/ importing the config pulled node:fs into that check and failed the
// build of every project. build/ holds the other build-time code, and its tests, for the same reason.
export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test/setup.ts"],
    include: ["src/**/*.{test,spec}.{ts,tsx}", "sitemap.test.ts", "build/**/*.test.ts"],
  },
});
