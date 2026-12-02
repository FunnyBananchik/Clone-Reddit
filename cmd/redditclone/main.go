package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"redditclone/internal/handler"
	"redditclone/internal/post"
	"redditclone/internal/user"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	//Sentry
	errSentry := sentry.Init(sentry.ClientOptions{
		Dsn:   "https://3f5935101e1fa97e68c4aa50db019b3c@o4512504473780224.ingest.de.sentry.io/4512504492261456",
		Debug: true,
	})
	if errSentry != nil {
		log.Fatal(errSentry)
	}
	defer sentry.Flush(2 * time.Second)
	//logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	//JWT
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("set JWT_SECRET befor starting the server")
	}

	mux := http.NewServeMux()
	rep := post.NewRepository(logger)
	newUser := user.NewRepository()
	hand := handler.NewPostHandler(rep, newUser, logger)
	//prometheus
	prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "redditclone_posts",
		Help: "curr number of posts in storage",
	}, func() float64 {
		count := rep.Count()
		return float64(count)
	}))
	requests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "total number of HTTP requests",
	}, []string{"method", "code"})
	prometheus.MustRegister(requests)
	//static
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/favicon.ico")
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/manifest.json")
	})
	//handlers
	mux.Handle("GET /metrics", promhttp.Handler())
	mux.HandleFunc("GET /api/posts", hand.GetPosts)
	mux.HandleFunc("GET /api/posts/", hand.GetPosts)
	mux.HandleFunc("GET /api/post/{postID}", hand.GetPostId)
	mux.HandleFunc("GET /api/posts/{category}", hand.GetPostCategory)
	mux.HandleFunc("GET /api/user/{username}", hand.GetPostsByUser)
	auth := handler.NewAuthHandler(newUser, secret)
	mux.HandleFunc("POST /api/register", auth.Register)
	mux.HandleFunc("POST /api/login", auth.Login)
	authMiddlewear := auth.AuthMiddlewear(http.HandlerFunc(hand.CreatePost))
	mux.Handle("POST /api/posts", authMiddlewear)
	mux.Handle("POST /api/posts/", authMiddlewear)
	createComment := http.HandlerFunc(hand.CreateComment)
	mux.Handle("POST /api/post/{postID}", auth.AuthMiddlewear(createComment))
	deleteComment := http.HandlerFunc(hand.DeleteComment)
	mux.Handle("DELETE /api/post/{postID}/{commentID}", auth.AuthMiddlewear(deleteComment))
	upvote := http.HandlerFunc(hand.Upvote)
	unvote := http.HandlerFunc(hand.Unvote)
	downvote := http.HandlerFunc(hand.Downvote)
	mux.Handle("GET /api/post/{postID}/upvote", auth.AuthMiddlewear(upvote))
	mux.Handle("GET /api/post/{postID}/unvote", auth.AuthMiddlewear(unvote))
	mux.Handle("GET /api/post/{postID}/downvote", auth.AuthMiddlewear(downvote))
	deletePost := http.HandlerFunc(hand.DeletePost)
	mux.Handle("DELETE /api/post/{postID}", auth.AuthMiddlewear(deletePost))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/index.html")
	})
	app := promhttp.InstrumentHandlerCounter(requests, handler.SentriMiddlewear(handler.LogRequest(logger, mux)))
	logger.Info("starting server", "addr", ":8080")
	err := http.ListenAndServe(":8080", app)
	if err != nil {
		fmt.Println("Не удалось запустить сервер")
	}
}
