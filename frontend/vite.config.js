import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
const proxy = Object.fromEntries(Object.entries({account:8080,adoption:8081,notification:8082}).map(([name,port]) => [`/api/${name}`, {target:`http://127.0.0.1:${port}`,changeOrigin:true,rewrite:path=>path.replace(new RegExp(`^/api/${name}`),'')} ]));
export default defineConfig({plugins:[react()],server:{port:5173,strictPort:true,proxy}});
