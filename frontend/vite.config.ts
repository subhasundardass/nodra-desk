import { defineConfig } from "vite";
import tailwindcss from "@tailwindcss/vite";
import viteReact from "@vitejs/plugin-react";

export default defineConfig({
<<<<<<< HEAD
  plugins: [viteReact(), tailwindcss()],
=======
  plugins: [
    tanstackStart({
      // Nodra's Go API is the backend in both desktop and browser deployments.
      // Build a static shell so Wails does not need a Node.js SSR server.
      spa: {
        enabled: true,
        prerender: {
          outputPath: "/index.html",
        },
      },
    }),
    viteReact(),
  ],
>>>>>>> origin/feat/cli-generate-doctype

  server: {
    host: "127.0.0.1",
    port: 5173,
    proxy: {
      "/api": "http://127.0.0.1:8080",
      "/healthz": "http://127.0.0.1:8080",
    },
  },
});
