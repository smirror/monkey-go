import { defineConfig } from "blume";

export default defineConfig({
  title: "Monkey Go",
  description: "Language specification, static analysis and interpreter internals.",
  content: { root: "docs" },
  github: { owner: "smirror", repo: "monkey-go" },
  agents: { llmsTxt: true, mcp: { enabled: false } },
  seo: { og: { enabled: false } },
});
