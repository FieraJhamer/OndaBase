# 🌊 ONDA BASE — E-commerce Estático & Mostrador Streetwear

Documentación y especificaciones técnicas para la landing/mostrador de ropa urbana **ONDA BASE**. Diseñado como un catálogo estático ligero, de alto rendimiento y fácil administración local para despliegue automático.

---

## 📐 1. Resumen del Proyecto

- **Marca:** ONDA BASE (`@ondabase_`)
- **Tipo de sitio:** Mostrador / Catálogo Estático (Jamstack).
- **Propósito:** Mostrar colecciones, productos destacados, categorías e información de marca con estética Streetwear.
- **Flujo de Compra/Atención:** Los usuarios seleccionan productos y talles en un carrito interactivo y, al hacer clic en **"Finalizar Pedido"**, se genera un mensaje estructurado con el detalle de la compra directo al **WhatsApp** de la tienda.
- **Backend:** Sin backend centralizado. Todos los datos se compilan de forma estática en tiempo de *build*.

---

## ⚙️ 2. Stack Tecnológico

1. **Sitio Web:** [Astro.build](https://astro.build/) + **Vite** en `web/` (HTML estático y soporte nativo para JSON/Markdown).
2. **Estilos:** CSS3 nativo (Variables CSS) respetando la paleta de colores urbana/oscura actual (`#0a0d0d`, `#c9c9c9`, `#2f2f2f`).
3. **Persistencia de Datos:** Archivos locales en `web/src/data/`: `productos.json`, `drops.json` y `config.json`.
4. **Administración Visual (App de Escritorio):** App nativa en Go con `lxn/walk` en `admin/`. Permite crear/modificar productos, drops, precios, imágenes y configuración sin tocar código. Las imágenes subidas se convierten a WebP (calidad 80, lado máximo 1600 px) y en **Ajustes** hay un botón **Optimizar imágenes** para procesar las existentes y actualizar sus referencias. El botón **Publicar** hace commit y push de los datos, `index.astro` e imágenes usando Git, y pushea un tag `deploy-*` que dispara el deploy (un push normal a `master` no despliega).
5. **Hosting & Deployment:** [Vercel](https://vercel.com/) o [Cloudflare Pages](https://pages.cloudflare.com/) con **Root Directory = `web`**. Deploy manual desde la app: **Publicar** pushea un tag `deploy-*` que dispara GitHub Actions.

---

## 📦 3. Estructura del Proyecto

```text
OndaBase/
├── web/                          # Sitio público Astro (autocontenido)
│   ├── public/
│   │   ├── uploads/              # Imágenes cargadas desde la app
│   │   └── ondabase.ico
│   ├── src/
│   │   ├── components/           # Componentes Astro reutilizables
│   │   ├── data/
│   │   │   ├── productos.json    # Fuente de verdad para los productos
│   │   │   ├── drops.json        # Drops y productos destacados
│   │   │   └── config.json       # Configuración (hero y nosotros)
│   │   ├── pages/
│   │   │   └── index.astro       # Página principal
│   │   └── styles/
│   │       └── global.css
│   ├── astro.config.mjs
│   ├── package.json
│   └── tsconfig.json
├── admin/                        # App de escritorio Go
│   ├── fonts/
│   ├── *.go
│   ├── *_test.go
│   ├── go.mod
│   ├── go.sum
│   ├── admin.manifest
│   └── rsrc.syso
├── admin.exe                     # Binario generado (ignorado)
├── .gitignore
├── AGENTS.md
├── CLAUDE.md
└── README.md
```

---

## 🛠️ 4. Comandos

```powershell
# Web
cd web
npm install
npm run build

# Admin
cd admin
go test ./...
go vet ./...
go run .
go build -trimpath -ldflags "-s -w -H=windowsgui" -o ../admin.exe .
```
