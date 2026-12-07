import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import wails from "@wailsio/runtime/plugins/vite";

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    proxy: {
      "/api": {
        target: "http://127.0.0.1:9246",
        changeOrigin: false,
      },
    },
  },
  plugins: [vue(), wails("./bindings")],
});
