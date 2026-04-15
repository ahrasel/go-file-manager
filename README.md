# Go Web File Manager

Secure, self-hosted file manager built with Go + Vue 3 for Docker volume management.

## Features

- Restricted filesystem access to `ROOT_PATH` only
- Path traversal protection and Windows/absolute path rejection
- Optional hidden file blocking (`ALLOW_HIDDEN_FILES=false`)
- Symlink traversal disabled
- File operations: list, upload, download, rename, move, delete, create folder
- File preview: image, text, PDF
- Pagination and lazy folder loading support
- Responsive modern UI (table/grid view)
- Multi-stage Docker build for lightweight deployment

## Project Structure

- `cmd/server`: application entrypoint
- `internal/config`: env config loading
- `internal/security`: centralized path validation
- `internal/service`: business logic
- `internal/repository/fs`: filesystem repository implementation
- `internal/handler/http`: REST handlers
- `web`: Vue 3 + Tailwind frontend

## Security Model

All incoming paths are treated as **relative to ROOT_PATH**.

Validation flow:

1. Input path is normalized.
2. Candidate filesystem path is built from `ROOT_PATH + userPath`.
3. The final path is validated as a strict subpath of `ROOT_PATH`.
4. Symlink traversal is blocked.

Examples:

- Valid: `/`, `/images/file.png`, `/docs/report.pdf`
- Rejected: `../../etc/passwd`, `/etc/shadow`, `C:\Windows\`

## Configuration

Set via `.env` or environment variables:

- `APP_PORT=8080`
- `ROOT_PATH=/app/data`
- `MAX_UPLOAD_SIZE=100MB`
- `ALLOW_HIDDEN_FILES=false`
- `AUTH_ENABLED=false`
- `AUTH_USERNAME=admin`
- `AUTH_PASSWORD=change-me`
- `STATIC_DIR=./web/dist`

## API Endpoints

- `GET /api/files?path=/&page=1&pageSize=100`
- `GET /api/search?path=/&q=invoice&limit=1000`
- `POST /api/upload` (multipart: `path`, `files`)
- `POST /api/folder` body: `{ "path": "/", "name": "docs" }`
- `PUT /api/rename` body: `{ "path": "/old.txt", "newName": "new.txt" }`
- `DELETE /api/delete?path=/old.txt`
- `POST /api/move` body: `{ "sourcePath": "/a.txt", "destinationPath": "/archive/a.txt" }`
- `GET /api/download?path=/a.txt`
- `GET /api/preview?path=/a.txt`
- `GET /api/public/config` returns auth feature flags
- `GET /api/auth/login` validates basic credentials for UI login flow

## Local Development

### Backend

```bash
go mod tidy
go test ./...
ROOT_PATH=./data APP_PORT=8080 go run ./cmd/server
```

### Frontend

```bash
cd web
npm install
npm run dev
```

Vite proxies `/api` to `http://localhost:8080`.

## Docker

### Build

```bash
docker build -t ahrasel/go-file-manager:latest .
```

### Run

```bash
docker run -d \
  -p 8080:8080 \
  -e ROOT_PATH=/app/data \
  -e MAX_UPLOAD_SIZE=100MB \
  -e ALLOW_HIDDEN_FILES=false \
  -e AUTH_ENABLED=true \
  -e AUTH_USERNAME=admin \
  -e AUTH_PASSWORD=change-me \
  -v /host/path:/app/data \
  --cap-drop ALL \
  --security-opt no-new-privileges:true \
  --name go-file-manager \
  ahrasel/go-file-manager:latest
```

### Docker Compose

```bash
docker compose up -d --build
```

## Publish to Docker Hub

```bash
docker login
docker build -t <dockerhub-username>/go-file-manager:latest .
docker push <dockerhub-username>/go-file-manager:latest
```

## Screenshots

Add your UI screenshots to `docs/screenshots/` and reference them here, for example:

- `docs/screenshots/dashboard.png`
- `docs/screenshots/upload-modal.png`
- `docs/screenshots/grid-view.png`

## Testing

Run unit tests:

```bash
go test ./...
```

Includes tests for:

- Path validation and traversal protection
- File service operations (upload/list/delete/move)

## Notes

- `AUTH_ENABLED` is currently a config toggle placeholder for adding Basic Auth or JWT.
- Use a reverse proxy and TLS in production.
