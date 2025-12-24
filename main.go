package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/csrf"
	"github.com/joho/godotenv"
	"github.com/mnmozi/salty-app/controllers"
	"github.com/mnmozi/salty-app/models"
	"github.com/mnmozi/salty-app/templates"
	"github.com/mnmozi/salty-app/views"
)

type config struct {
	Templates_s3 models.S3Config
	OpenAIConfig models.OpenAIConfig
}

func getEnvWithFallback(primary, fallback string) string {
	val := os.Getenv(primary)
	if val == "" {
		return os.Getenv(fallback)
	}
	return val
}

func loadEnvConfig() (config, error) {
	var cfg config
	err := godotenv.Load()
	if err != nil {
		return cfg, fmt.Errorf("error loading .env file: %w", err)
	}
	template_bucket := os.Getenv("TEMPLATES_S3_BUCKET")
	template_region := getEnvWithFallback("TEMPLATES_AWS_REGION", "AWS_DEFAULT_REGION")
	fmt.Println("template_region", template_region)
	template_prefix := os.Getenv("TEMPLATES_S3_PREFIX")
	cfg.Templates_s3.Bucket = &template_bucket
	cfg.Templates_s3.Region = &template_region
	cfg.Templates_s3.Prefix = &template_prefix
	cfg.Templates_s3.AwsConfig = &aws.Config{
		Region: cfg.Templates_s3.Region,
	}

	openai_key := os.Getenv("OPENAI_API_KEY")
	openai_model := os.Getenv("OPENAI_MODEL")
	cfg.OpenAIConfig.APIKey = &openai_key
	cfg.OpenAIConfig.Model = &openai_model

	return cfg, nil
}

func main() {

	cfg, err := loadEnvConfig()

	if err != nil {
		panic(err)
	}

	tpl := views.Must(views.ParseFS(templates.FS, "home.gohtml", "tailwind.gohtml"))

	csrfMw := csrf.Protect(
		[]byte("gFvi45R4fy5xNBlnEeZtQbfAVCYEIAUX"),
		csrf.Secure(false),
	)

	r := chi.NewRouter()
	r.Use(csrfMw)
	r.Use(middleware.Logger)
	r.Get("/", controllers.StaticHandler(tpl))

	template_s3_service := models.S3Service{
		S3Config: &cfg.Templates_s3,
	}
	openai_svc := models.OpenAIService{
		OpenAIConfig: &cfg.OpenAIConfig,
	}

	tgService := models.TgService{
		Templates_s3_service: &template_s3_service,
		Openai_svc:           &openai_svc,
	}
	tgC := controllers.Tg{
		TgService: &tgService,
	}
	tgC.Templates.New = views.Must(views.ParseFS(
		templates.FS, "tg.gohtml", "tailwind.gohtml"))
	// r.Get("/", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Write([]byte("welcome"))
	// })
	r.Route("/tg", func(r chi.Router) {
		r.Get("/", tgC.New)
		r.Post("/suggest", tgC.Suggest)
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Page not found", http.StatusNotFound)
	})

	fmt.Println("starting the server on :3000")
	http.ListenAndServe(":3000", r)
}
