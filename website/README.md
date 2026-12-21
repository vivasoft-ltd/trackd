# trackd docs site

User documentation for trackd, built with [Starlight](https://starlight.astro.build).

```sh
npm install
npm run dev      # http://localhost:4321
npm run build    # static site in dist/
```

Pages live in `src/content/docs/`. The sidebar is generated from the folders (`start`, `guides`, `api`, `reference`); set the order with `sidebar.order` in each page's frontmatter.
