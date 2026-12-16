import { resolve } from "path";
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// 作为主站的独立静态子应用构建，产物交给主站 frontend/public/image-studio 托管。
// 入口使用 studio.html 而非 index.html：Go 内嵌静态服务会对其中的 index.html
// 做目录重定向，改用独立文件名可由嵌入服务直接返回，且不会与主站入口冲突。
export default defineConfig({
  base: "/image-studio/",
  plugins: [react()],
  build: {
    outDir: "../public/image-studio",
    emptyOutDir: true,
    rollupOptions: {
      input: resolve(__dirname, "studio.html"),
    },
  },
});
