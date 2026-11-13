import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

const devProxyTarget = process.env.VITE_DEV_PROXY_TARGET ?? "http://127.0.0.1:8082";
const devPort = Number(process.env.VITE_DEV_PORT ?? 8081);

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    host: "0.0.0.0",
    port: devPort,
    strictPort: true,
    proxy: {
      "/api": {
        target: devProxyTarget,
        changeOrigin: true,
        ws: true,
      },
      "/healthz": {
        target: devProxyTarget,
        changeOrigin: true,
      },
      "/h5": {
        target: devProxyTarget,
        changeOrigin: true,
      },
      "/amis-sdk": {
        target: devProxyTarget,
        changeOrigin: true,
      },
      "/static/uploads/goview": {
        target: devProxyTarget,
        changeOrigin: true,
      },
    },
  },
});
