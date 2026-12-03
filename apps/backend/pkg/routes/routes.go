package routes

import (
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/fahmialfareza/malanghub/backend/controllers"
	authpkg "github.com/fahmialfareza/malanghub/backend/pkg/auth"
	"github.com/fahmialfareza/malanghub/backend/pkg/middleware"
	"github.com/fahmialfareza/malanghub/backend/pkg/validators"
)

func Register(r *gin.Engine) {
	// per-IP attempt limits; /api/auth and /api/users mirrors share a bucket
	signinLimit := middleware.RateLimitByIP("signin", authRateLimitPerHour(), time.Hour)
	signupLimit := middleware.RateLimitByIP("signup", authRateLimitPerHour(), time.Hour)
	// Google/Apple sign-in calls the identity provider on every request;
	// twice the password limit leaves room for users sharing a carrier NAT.
	federatedLimit := middleware.RateLimitByIP("federated", 2*authRateLimitPerHour(), time.Hour)

	// Responses are private by default; publicCache marks GETs that are the
	// same for every caller as cacheable by Cloudflare for a short time.
	publicCache := middleware.PublicCache(time.Minute)

	api := r.Group("/api", middleware.NoStore())
	{
		auth := api.Group("/auth")
		auth.POST("/signup", signupLimit, controllers.Signup)
		auth.POST("/signin", signinLimit, controllers.Signin)
		auth.POST("/google", federatedLimit, controllers.GoogleSignIn)
		auth.POST("/apple", federatedLimit, controllers.AppleSignIn)

		users := api.Group("/users")
		// Mirror original Node routes: GET /api/users returns profile when authenticated
		users.GET("", authpkg.JWTMiddleware(), controllers.GetProfile)
		users.POST("/signup", signupLimit, controllers.Signup)
		users.POST("/signin", signinLimit, controllers.Signin)
		users.POST("/google", federatedLimit, controllers.GoogleSignIn)
		users.POST("/apple", federatedLimit, controllers.AppleSignIn)
		users.PUT("", authpkg.JWTMiddleware(), controllers.UpdateProfile)
		users.DELETE("", authpkg.JWTMiddleware(), controllers.DeleteAccount)
		// Admin listing endpoint kept at /all
		users.GET("/all", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.ListUsers)
		users.POST("", signupLimit, authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.CreateUser)
		users.GET("/profile", authpkg.JWTMiddleware(), controllers.GetProfile)
		users.GET("/:id", publicCache, controllers.GetUser)

		// news
		news := api.Group("/news")
		{
			news.GET("", publicCache, middleware.AdvancedResults("news"), controllers.ListNews)
			news.GET("/myNews", authpkg.JWTMiddleware(), middleware.AdvancedResults("news"), controllers.MyNews)
			news.GET("/search", publicCache, middleware.AdvancedResults("news"), controllers.ListNews)
			news.GET("/:slug", publicCache, controllers.GetNewsBySlug)
			news.POST("", authpkg.JWTMiddleware(), validators.NewsCreateValidator(), controllers.CreateNews)
			news.PUT("/:id", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), validators.NewsUpdateValidator(), controllers.UpdateNews)
			news.DELETE("/:id", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.DeleteNews)
		}

		// categories
		categories := api.Group("/newsCategories")
		{
			categories.GET("", publicCache, controllers.GetAllCategories)
			categories.GET("/:slug", publicCache, controllers.GetCategoryBySlug)
			categories.POST("", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), validators.CategoryCreateValidator(), controllers.CreateCategory)
			categories.PUT("/:id", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.UpdateCategory)
			categories.DELETE("/:id", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.DeleteCategory)
		}

		// tags
		tags := api.Group("/newsTags")
		{
			tags.GET("", publicCache, controllers.GetAllTags)
			tags.GET("/:slug", publicCache, controllers.GetTagBySlug)
			tags.POST("", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), validators.TagCreateValidator(), controllers.CreateTag)
			tags.PUT("/:id", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.UpdateTag)
			tags.DELETE("/:id", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.DeleteTag)
		}

		// native app feature flags
		api.GET("/native/review", controllers.NativeReviewStatus)

		// images (simple upload endpoint)
		images := api.Group("/upload")
		{
			images.POST("", authpkg.JWTMiddleware(), controllers.ImageUpload)
		}

		// news drafts
		drafts := api.Group("/newsDrafts")
		{
			drafts.GET("", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.GetAllDrafts)
			drafts.POST("", authpkg.JWTMiddleware(), validators.NewsCreateValidator(), controllers.CreateDraft)
			drafts.GET("/myDrafts", authpkg.JWTMiddleware(), controllers.MyDrafts)
			drafts.PUT("/:id", authpkg.JWTMiddleware(), validators.NewsUpdateValidator(), controllers.UpdateDraft)
			drafts.DELETE("/:id", authpkg.JWTMiddleware(), controllers.DeleteDraft)
			drafts.GET("/:slug", authpkg.JWTMiddleware(), controllers.GetDraftBySlug)
		}

		// Ask AI (RAG over news), free for everyone with a per-IP limit
		aiGroup := api.Group("/ai")
		{
			aiGroup.POST("/ask", middleware.RateLimitByIP("ai", aiRateLimitPerHour(), time.Hour), controllers.AskAI)
			aiGroup.POST("/reindex", authpkg.JWTMiddleware(), authpkg.AdminMiddleware(), controllers.ReindexAI)
		}

		// comments
		comments := api.Group("/newsComments")
		commentLimit := middleware.RateLimitByUser("comment", 30, time.Hour)
		{
			comments.GET("/:id", controllers.GetCommentsByNews)
			comments.POST("/:id", authpkg.JWTMiddleware(), commentLimit, controllers.CreateComment)
			comments.POST("/commentReply/:id", authpkg.JWTMiddleware(), commentLimit, controllers.CreateCommentByComment)
		}
	}
}

// authRateLimitPerHour reads AUTH_RATE_LIMIT_PER_HOUR (default 30), the
// per-IP limit for each of signin and signup (Google/Apple sign-in gets twice
// this). 0 disables them.
func authRateLimitPerHour() int {
	if n, err := strconv.Atoi(os.Getenv("AUTH_RATE_LIMIT_PER_HOUR")); err == nil {
		return n
	}
	return 30
}

// aiRateLimitPerHour reads AI_RATE_LIMIT_PER_HOUR (default 10).
func aiRateLimitPerHour() int {
	if n, err := strconv.Atoi(os.Getenv("AI_RATE_LIMIT_PER_HOUR")); err == nil {
		return n
	}
	return 10
}
