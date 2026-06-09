# Container Deployment

This project can run as a Docker Compose stack with four services:

- `frontend`: Vue static app served by Nginx
- `backend`: Go API service
- `postgres`: PostgreSQL database
- `redis`: Redis for task stream/history

## Prerequisites

- Docker Desktop is running.
- `backend/.env` contains a valid `OPENAI_API_KEY`, or copy `.env.docker.example` to `.env` and fill it in.
- The Compose defaults use `docker.m.daocloud.io` for `node/golang/debian` build images because Docker Hub may be slow or blocked on some networks. Override `GO_IMAGE`, `RUNTIME_IMAGE`, and `NODE_IMAGE` in `.env` if you want to use Docker Hub directly.

## Start

From the project root:

```bash
docker compose up -d --build
```

Open:

```text
http://localhost:3000
```

The frontend Nginx container proxies `/api/*` to the backend container, so the browser does not need to call port `8080` directly.

## Logs

```bash
docker compose logs -f backend
docker compose logs -f frontend
```

## Stop

```bash
docker compose down
```

## Reset Database Data

This removes PostgreSQL, Redis, and export-file volumes:

```bash
docker compose down -v
```

## Useful Notes

- `postgres` and `redis` are internal-only by default and do not bind host ports.
- The frontend binds host port `3000`. Override it with:

```bash
FRONTEND_PORT=8088 docker compose up -d --build
```

- Exported files are persisted in the `backend_exports` Docker volume.
- Database migrations run automatically when the backend starts.
