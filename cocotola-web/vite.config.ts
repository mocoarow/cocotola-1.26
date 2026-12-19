import { reactRouter } from "@react-router/dev/vite";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [tailwindcss(), reactRouter()],
  // Vite rebuilds dependencies it discovers late, which can leave an open page unhydrated.
  optimizeDeps: {
    entries: ["app/root.tsx", "app/routes/**/*.tsx", "!app/**/*.test.tsx"],
  },
  resolve: {
    tsconfigPaths: true,
  },
  server: {
    port: Number(process.env.WEB_HTTP_PORT || 5173),
  },
});
