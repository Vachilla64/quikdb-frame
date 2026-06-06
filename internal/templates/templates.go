package templates

// ServerTemplate is the generated Fiber web server scaffold.
const ServerTemplate = `package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/websocket/v2"
)

// Config holds environment-driven application configuration.
type Config struct {
	Port      string
	MongoURI  string
	DBName    string
}

func loadConfig() Config {
	cfg := Config{
		Port:     getEnv("PORT", "3000"),
		MongoURI: getEnv("MONGO_URI", ""),
		DBName:   getEnv("DB_NAME", "quikdb"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func main() {
	cfg := loadConfig()

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ServerHeader:          "QuikDB-Frame",
		ReduceMemoryUsage:     true,
	})

	// --- Middleware ---
	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} ${path}\n",
	}))
	app.Use(recover.New())

	// --- Health Check ---
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{
			"status":  "ok",
			"service": "quikdb-frame",
		})
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{
			"status":  "ok",
			"service": "quikdb-frame",
		})
	})

	// --- WebSocket ---
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	app.Get("/ws", websocket.New(func(c *websocket.Conn) {
		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				log.Println("ws read error:", err)
				break
			}
			log.Printf("ws recv: %s", msg)
			if err = c.WriteMessage(mt, msg); err != nil {
				log.Println("ws write error:", err)
				break
			}
		}
	}))

	// --- {{ROUTES_PLACEHOLDER}} ---

	// --- Graceful Shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("Shutting down...")
		app.Shutdown()
	}()

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("QuikDB-Frame listening on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
`

// DockerfileTemplate is the multi-stage Dockerfile for scratch deployment.
const DockerfileTemplate = `# ============================================
# Stage 1: Build
# ============================================
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Copy source
COPY . .

# Initialize module and fetch dependencies
RUN go mod init app && go mod tidy

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /build/app .

# ============================================
# Stage 2: Scratch (production)
# ============================================
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /build/app /app

EXPOSE ${PORT}

ENTRYPOINT ["/app"]
`

// QuikDBJSONTemplate is the deployment manifest.
const QuikDBJSONTemplate = `{
  "buildCommand": "go build -o app",
  "startCommand": "./app",
  "envVars": {}
}
`

// GoModTemplate is the go.mod for generated applications.
const GoModTemplate = `module app

go 1.22

require (
	github.com/gofiber/fiber/v2 v2.52.5
	github.com/gofiber/websocket/v2 v2.2.1
)
`

// ModelTemplate is the Go struct template for database models.
const ModelTemplate = `package models

// {{.Name}} represents the {{.OriginalName}} model.
type {{.Name}} struct {
{{range .Fields}}	{{.GoName}} {{.GoType}} ` + "`" + `json:"{{.JSONName}}" bson:"{{.BSONName}}"` + "`" + `
{{end}}}
`

// RepositoryTemplate is the MongoDB repository for a model.
const RepositoryTemplate = `package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// {{.Name}}Repository handles CRUD for {{.Name}} documents.
type {{.Name}}Repository struct {
	collection *mongo.Collection
}

// New{{.Name}}Repository creates a new repository.
func New{{.Name}}Repository(db *mongo.Database) *{{.Name}}Repository {
	return &{{.Name}}Repository{
		collection: db.Collection("{{.CollectionName}}"),
	}
}

func (r *{{.Name}}Repository) FindAll(ctx context.Context) ([]bson.M, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []bson.M
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *{{.Name}}Repository) FindByID(ctx context.Context, id string) (bson.M, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var result bson.M
	err = r.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&result)
	return result, err
}

func (r *{{.Name}}Repository) Insert(ctx context.Context, doc interface{}) (*mongo.InsertOneResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return r.collection.InsertOne(ctx, doc)
}

func (r *{{.Name}}Repository) Update(ctx context.Context, id string, update interface{}) (*mongo.UpdateResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	return r.collection.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$set": update})
}

func (r *{{.Name}}Repository) Delete(ctx context.Context, id string) (*mongo.DeleteResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	return r.collection.DeleteOne(ctx, bson.M{"_id": oid})
}
`

// InMemoryStoreTemplate generates a concurrent-safe in-memory store.
const InMemoryStoreTemplate = `package store

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// {{.Name}}Store is a concurrent-safe in-memory store for {{.Name}} entities.
type {{.Name}}Store struct {
	mu    sync.RWMutex
	items map[string]map[string]interface{}
	seq   atomic.Int64
}

// New{{.Name}}Store creates a new in-memory store.
func New{{.Name}}Store() *{{.Name}}Store {
	return &{{.Name}}Store{
		items: make(map[string]map[string]interface{}),
	}
}

// FindAll returns all items.
func (s *{{.Name}}Store) FindAll() []map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]map[string]interface{}, 0, len(s.items))
	for _, v := range s.items {
		result = append(result, v)
	}
	return result
}

// FindByID returns a single item by ID.
func (s *{{.Name}}Store) FindByID(id string) (map[string]interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}

// Insert adds a new item and returns its generated ID.
func (s *{{.Name}}Store) Insert(data map[string]interface{}) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := fmt.Sprintf("%%d", s.seq.Add(1))
	data["id"] = id
	s.items[id] = data
	return id
}

// Update modifies an existing item.
func (s *{{.Name}}Store) Update(id string, data map[string]interface{}) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	data["id"] = id
	s.items[id] = data
	return true
}

// Delete removes an item by ID.
func (s *{{.Name}}Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}
`

// ConvertedServerTemplate is the server template used by the converter,
// with injected routes and store initialization.
const ConvertedServerTemplate = `package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/websocket/v2"
)

// Config holds environment-driven application configuration.
type Config struct {
	Port     string
	MongoURI string
	DBName   string
}

func loadConfig() Config {
	return Config{
		Port:     getEnv("PORT", "3000"),
		MongoURI: getEnv("MONGO_URI", ""),
		DBName:   getEnv("DB_NAME", "quikdb"),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

{{.StoreTypes}}

{{.StoreInit}}

func main() {
	cfg := loadConfig()
	_ = cfg

	stores := initStores()

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ServerHeader:          "QuikDB-Frame",
		ReduceMemoryUsage:     true,
	})

	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} ${path}\n",
	}))
	app.Use(recover.New())

	// --- Health Check ---
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"status": "ok", "service": "quikdb-frame"})
	})
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"status": "ok", "service": "quikdb-frame"})
	})

	// --- WebSocket ---
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})
	app.Get("/ws", websocket.New(func(c *websocket.Conn) {
		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				break
			}
			c.WriteMessage(mt, msg)
		}
	}))

	// --- Converted Routes ---
{{.Routes}}

	// --- Graceful Shutdown ---
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		log.Println("Shutting down...")
		app.Shutdown()
	}()

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("QuikDB-Frame listening on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
`

// RouteHandlerTemplate is a single route handler snippet.
const RouteHandlerTemplate = `	app.{{.Method}}("{{.Path}}", func(c *fiber.Ctx) error {
{{.Body}}
	})
`
