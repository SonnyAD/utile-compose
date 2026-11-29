# https://utile.space

This monorepo holds the services running the website https://utile.space.
The website provides diverse services, mostly aimed at software engineers.

![utile.space home page](docs/home.png)

## Layout

- `apps/front`: the website, in SvelteKit 3 and Svelte 5 (Node 22.17 or later)
- `apps/api`: the API, in Go, served under `/api`

## Run it locally

The whole stack, with Docker:

```bash
VITE_API_URL=http://localhost:3000/api docker compose up --build --pull never
```

Then open http://localhost:2000. Without `VITE_API_URL`, the front calls the production API.
`--pull never` keeps Compose from pulling the production images instead of building yours.

The front alone, with hot reload, against the production API:

```bash
cd apps/front && npm install && npm run dev
```

Or against a local API:

```bash
cd apps/api && go run .                                          # http://localhost:3000/api
cd apps/front && VITE_API_URL=http://localhost:3000/api npm run dev
```

## Deployment

The `docker-compose.yml` is also used by the CI, with GitHub Actions on the production server, to deploy the latest versions of the services.
