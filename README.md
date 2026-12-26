# ONDA BASE

Catálogo estático de ropa urbana hecho con Astro y app de escritorio en Go para administrar productos, drops, configuración e imágenes.

## Estructura

```text
OndaBase/
├── web/                  # Sitio público Astro (deployable autocontenido)
│   ├── public/uploads/   # Imágenes del catálogo
│   ├── src/data/         # productos.json, drops.json, config.json
│   ├── src/pages/        # index.astro
│   ├── src/components/   # Componentes Astro
│   └── src/styles/
├── admin/                # App de escritorio Go (walk)
│   ├── go.mod
│   ├── go.sum
│   ├── *.go
│   └── fonts/
├── admin.exe             # Binario generado (ignorado por git)
├── .gitignore
├── AGENTS.md
├── CLAUDE.md
└── README.md
```

## Web (Astro)

Requiere Node.js >= 22.12.

```powershell
cd web
npm install
npm run dev       # desarrollo en http://localhost:4321
npm run build     # genera web/dist/
npm run preview   # previsualiza el build
```

En Vercel o Cloudflare Pages, configurar **Root Directory = `web`**.

## Admin (Go)

Requiere Go 1.26.4. La app edita `web/src/data/*.json` y copia las imágenes nuevas a `web/public/uploads/`. No hace commit ni push: esos pasos quedan manuales.

```powershell
cd admin
go test ./...
go vet ./...
go run .          # ejecuta la app desde el código
go build -trimpath -ldflags "-s -w -H=windowsgui" -o ../admin.exe .
```

Desde la raíz del repo también se puede abrir el binario ya compilado:

```powershell
.\admin.exe
```

La app busca la raíz del repo subiendo desde su ubicación o desde el directorio actual. También acepta una ruta al repo como argumento: `.\admin.exe C:\ruta\a\OndaBase`.
