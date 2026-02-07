package main

import (
	"log"

	"petiverse_api/internal/core/domain"
	"petiverse_api/internal/handlers"
	"petiverse_api/internal/middleware"
	"petiverse_api/internal/repositories"
	"petiverse_api/internal/services"
	"petiverse_api/pkg/database"

	_ "petiverse_api/docs" // Import generated docs

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/joho/godotenv"
)

// @title Petiverse API
// @version 1.0
// @description This is a sample API for managing Users and Pets in Petiverse.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@petiverse.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:3000
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Load environment variables
	if err := godotenv.Load("C:\\Users\\vahde\\Desktop\\petiverse_api\\.env"); err != nil {
		log.Printf("Error loading .env file: %v", err)
	}

	// Connect to database
	database.Connect()

	// Run Migrations
	database.Migrate(&domain.User{}, &domain.Pet{})

	// Initialize Repositories
	userRepo := repositories.NewUserRepository(database.DB)
	petRepo := repositories.NewPetRepository(database.DB)

	// Initialize Services
	userService := services.NewUserService(userRepo)
	petService := services.NewPetService(petRepo)

	// Initialize Handlers
	userHandler := handlers.NewUserHandler(userService)
	petHandler := handlers.NewPetHandler(petService)

	// Initialize Fiber app
	app := fiber.New()

	app.Get("/swagger/*", swagger.HandlerDefault) // Swagger Endpoint

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to Petiverse API!")
	})

	// Initialize Middleware
	// (Ensure you imported "petiverse_api/internal/middleware")

	// User Routes (Public)
	users := app.Group("/users")
	users.Post("/register", userHandler.Register)
	users.Post("/login", userHandler.Login)

	// User Routes (Protected)
	users.Get("/:id", middleware.Protected(), userHandler.GetUser)
	users.Put("/:id", middleware.Protected(), userHandler.UpdateUser)
	users.Delete("/:id", middleware.Protected(), userHandler.DeleteUser)
	users.Get("/:id/pets", middleware.Protected(), petHandler.GetUserPets)

	// Pet Routes (Protected)
	pets := app.Group("/pets", middleware.Protected())
	pets.Post("/", petHandler.CreatePet)
	pets.Get("/:id", petHandler.GetPet)
	pets.Put("/:id", petHandler.UpdatePet)
	pets.Delete("/:id", petHandler.DeletePet)


	// Start server
	log.Fatal(app.Listen(":3000"))
}
