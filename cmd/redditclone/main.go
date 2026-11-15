package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"redditclone/internal/handler"
	"redditclone/internal/post"
	"redditclone/internal/user"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("set JWT_SECRET befor starting the server")
	}
	app := http.NewServeMux()
	rep := post.NewRepository()
	newUser := user.NewRepository()

	fs := http.FileServer(http.Dir("./static"))
	app.Handle("/static/", http.StripPrefix("/static/", fs))
	app.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/favicon.ico")
	})
	app.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/manifest.json")
	})

	hand := handler.NewPostHandler(rep, newUser)
	app.HandleFunc("GET /api/posts/", hand.GetPosts)
	//app.HandleFunc("/api/posts", hand.GetPosts)
	app.HandleFunc("GET /api/post/{postID}", hand.GetPostId)
	app.HandleFunc("GET /api/posts/{category}", hand.GetPostCategory)
	app.HandleFunc("GET /api/user/{username}", hand.GetPostsByUser)
	auth := handler.NewAuthHandler(newUser, secret)
	app.HandleFunc("POST /api/register", auth.Register)
	app.HandleFunc("POST /api/login", auth.Login)
	authMiddlewear := auth.AuthMiddlewear(http.HandlerFunc(hand.CreatePost))
	app.Handle("POST /api/posts", authMiddlewear)
	createComment := http.HandlerFunc(hand.CreateComment)
	app.Handle("POST /api/post/{postID}", auth.AuthMiddlewear(createComment))
	deleteComment := http.HandlerFunc(hand.DeleteComment)
	app.Handle("DELETE /api/post/{postID}/{commentID}", auth.AuthMiddlewear(deleteComment))
	upvote := http.HandlerFunc(hand.Upvote)
	unvote := http.HandlerFunc(hand.Unvote)
	downvote := http.HandlerFunc(hand.Downvote)
	app.Handle("GET /api/post/{postID}/upvote", auth.AuthMiddlewear(upvote))
	app.Handle("GET /api/post/{postID}/unvote", auth.AuthMiddlewear(unvote))
	app.Handle("GET /api/post/{postID}/downvote", auth.AuthMiddlewear(downvote))
	deletePost := http.HandlerFunc(hand.DeletePost)
	app.Handle("DELETE /api/post/{postID}", auth.AuthMiddlewear(deletePost))
	app.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	app.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/index.html")
	})
	err := http.ListenAndServe(":8080", app)
	if err != nil {
		fmt.Println("Не удалось запустить сервер")
	}
}
