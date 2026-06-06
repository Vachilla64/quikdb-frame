package main

import (
	"fmt"
	"sync"
	"sync/atomic"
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

// Stores holds all in-memory data stores.
type Stores struct {
	Task map[string]map[string]interface{}
	User map[string]map[string]interface{}
	Post map[string]map[string]interface{}
	mu sync.RWMutex
	seq int64
}


func initStores() *Stores {
	return &Stores{
		Task: make(map[string]map[string]interface{}),
		User: make(map[string]map[string]interface{}),
		Post: make(map[string]map[string]interface{}),
	}
}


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
	app.Get("/tasks", func(c *fiber.Ctx) error {
		stores.mu.RLock()
		items := make([]map[string]interface{}, 0, len(stores.Task))
		for _, v := range stores.Task {
			items = append(items, v)
		}
		stores.mu.RUnlock()
		return c.JSON(items)
	})

	app.Get("/tasks/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		stores.mu.RLock()
		item, ok := stores.Task[id]
		stores.mu.RUnlock()
		if !ok {
			return c.Status(404).JSON(fiber.Map{"error": "not found"})
		}
		return c.JSON(item)
	})

	app.Post("/tasks", func(c *fiber.Ctx) error {
		var body map[string]interface{}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		stores.mu.Lock()
		id := fmt.Sprintf("%d", atomic.AddInt64(&stores.seq, 1))
		body["id"] = id
		stores.Task[id] = body
		stores.mu.Unlock()
		return c.Status(201).JSON(body)
	})

	app.Put("/tasks/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var body map[string]interface{}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		stores.mu.Lock()
		if _, ok := stores.Task[id]; !ok {
			stores.mu.Unlock()
			return c.Status(404).JSON(fiber.Map{"error": "not found"})
		}
		body["id"] = id
		stores.Task[id] = body
		stores.mu.Unlock()
		return c.JSON(body)
	})

	app.Delete("/tasks/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		stores.mu.Lock()
		if _, ok := stores.Task[id]; !ok {
			stores.mu.Unlock()
			return c.Status(404).JSON(fiber.Map{"error": "not found"})
		}
		delete(stores.Task, id)
		stores.mu.Unlock()
		return c.Status(204).Send(nil)
	})

	app.Get("/users", func(c *fiber.Ctx) error {
		stores.mu.RLock()
		items := make([]map[string]interface{}, 0, len(stores.User))
		for _, v := range stores.User {
			items = append(items, v)
		}
		stores.mu.RUnlock()
		return c.JSON(items)
	})

	app.Get("/users/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		stores.mu.RLock()
		item, ok := stores.User[id]
		stores.mu.RUnlock()
		if !ok {
			return c.Status(404).JSON(fiber.Map{"error": "not found"})
		}
		return c.JSON(item)
	})

	app.Post("/users", func(c *fiber.Ctx) error {
		var body map[string]interface{}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		stores.mu.Lock()
		id := fmt.Sprintf("%d", atomic.AddInt64(&stores.seq, 1))
		body["id"] = id
		stores.User[id] = body
		stores.mu.Unlock()
		return c.Status(201).JSON(body)
	})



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
