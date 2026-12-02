import { defineConfig } from "astro/config";
import react from "@astrojs/react";
import node from "@astrojs/node";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  output: "server", // CRITICAL: Required for SSR middleware to run on page requests
  integrations: [react()],
  adapter: node({
    mode: "standalone",
  }),
  devToolbar: {
    enabled: process.env.E2E_TESTING !== "true",
  },
  vite: {
    plugins: [tailwindcss()],
    envDir: "..",
    envPrefix: ["VITE_", "SUPABASE_", "PUBLIC_"],
    resolve: {
      tsconfigPaths: true,
      dedupe: ["react", "react-dom"],
    },
  },
});
