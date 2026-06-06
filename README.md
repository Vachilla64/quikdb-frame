# quikdb-frame

Hyper-optimized web framework scaffold & CLI converter for QuikDB's distributed edge container architecture.

## Performance Targets

| Metric | Target |
|---|---|
| Docker Image | < 15MB |
| Idle RAM | < 10MB |
| Cold Start | < 200ms |
| Architecture | linux/amd64 |

## Installation

```bash
go install github.com/Vachilla64/quikdb-frame@latest
```

## Commands

### `quikdb-frame init [directory]`

Scaffolds a new Go/Fiber web application optimized for scratch Docker images.

```bash
quikdb-frame init ./my-app
```

Generates: `server.go`, `Dockerfile` (multi-stage scratch), `quikdb.json`

### `quikdb-frame convert <path> --from nestjs`

Converts an existing NestJS application to Go/Fiber.

```bash
quikdb-frame convert ./my-nestjs-app --from nestjs
```

**What it extracts:**
- Routes from `@Controller`, `@Get()`, `@Post()`, `@Put()`, `@Delete()`, `@Patch()` decorators
- Mongoose schemas (`@Schema()` / `new Schema()`)
- Prisma models from `.prisma` files

**What it generates:**
- Go structs with `json` + `bson` tags
- Concurrent-safe in-memory stores (`sync.RWMutex`)
- MongoDB repository stubs
- Fiber route handlers with full CRUD
- `Dockerfile` + `quikdb.json`

**Sample output:**
```
Scanning project...
Found: Routes, Middleware, Models, WebSockets.
Converting... Done.

Output: ./my-nestjs-app-converted/

Before (Node.js):
  Docker Image: ~340MB
  Cold Start: 2.5s
  RAM Usage: 80MB

After (quikdb-frame Go):
  Docker Image: < 15MB
  Cold Start: < 60ms
  RAM Usage: < 6MB

Features Lost: 0
```

## Stack

- **CLI**: [cobra](https://github.com/spf13/cobra)
- **HTTP**: [fiber/v2](https://github.com/gofiber/fiber)
- **WebSocket**: [gofiber/websocket/v2](https://github.com/gofiber/websocket)
- **Database**: [mongo-driver](https://go.mongodb.org/mongo-driver) (generated stubs)

## License

MIT
