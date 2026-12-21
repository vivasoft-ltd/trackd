# trackd docs site

User documentation for trackd, built with [Starlight](https://starlight.astro.build) and published at **https://vivasoft-ltd.github.io/trackd/**.

```sh
npm install
npm run dev      # http://localhost:4321/trackd/
npm run build    # static site in dist/
```

Pages live in `src/content/docs/`. The sidebar is generated from the folders (`start`, `guides`, `api`, `reference`); set the order with `sidebar.order` in each page's frontmatter.

The site is served under `/trackd/`, so links between pages must start with it: `[Quick start](/trackd/start/quick-start/)`.

Every push to `main` that changes `website/` deploys the site with [`.github/workflows/docs.yml`](../.github/workflows/docs.yml).
