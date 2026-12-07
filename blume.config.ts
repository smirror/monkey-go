import { defineConfig } from "blume";

export default defineConfig({
  title: "Monkey Go",
  description: "Language syntax, examples, types, and standard library.",
  content: { root: "docs" },
  github: { owner: "smirror", repo: "monkey-go" },
  agents: { llmsTxt: true, mcp: { enabled: false } },
  seo: { og: { enabled: false } },
});
