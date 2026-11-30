# Deployment

utile.space runs on the `france` server (46.202.168.34), next to other sites.
The host nginx terminates TLS and proxies `/` to `127.0.0.1:2000` (front) and
`/api/` to `127.0.0.1:3000` (API). `/beathoven/` and `/pdf/` are static folders
under `/srv/utile/`.

## How a deploy works

1. A push to `main` runs the CI. It tests the app that changed, then publishes
   `ghcr.io/sonnyad/utile-space-front:main` or `utile-space-api:main`.
2. The `deploy` job runs in the `production` environment, which only accepts
   the `main` branch. It connects over SSH with a dedicated key. On the server,
   `authorized_keys` forces that key to run `/opt/utile-space/deploy.sh` and
   nothing else. The script pulls the new image and restarts the service.

## Files on the server, in `/opt/utile-space`

- `compose.yml`: copy of [compose.yml](compose.yml)
- `deploy.sh`: copy of [deploy.sh](deploy.sh), executable
- `api.env`: `NOTION_SECRET` and `NOTION_DATABASE_ID` for the links page, mode 600

The deploy key line in `/root/.ssh/authorized_keys`:

```
restrict,command="/opt/utile-space/deploy.sh" ssh-ed25519 AAAA… github-actions-utile-space-deploy
```

## GitHub settings

- Secrets: `DEPLOY_SSH_KEY` (private key), `DEPLOY_KNOWN_HOSTS` (the server's
  host key line), `DEPLOY_HOST` (the server address)
- Environment `production`, limited to the `main` branch, without approval
- Packages `utile-space-front` and `utile-space-api`: public, so the server
  pulls them without a token

## Deploy by hand, or roll back

```bash
ssh france 'cd /opt/utile-space && SSH_ORIGINAL_COMMAND=all ./deploy.sh'
ssh france 'cd /opt/utile-space && docker compose up -d front'   # after editing the image tag
```
