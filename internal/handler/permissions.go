package handler

import "redditclone/internal/post"

func PermissionsOnDeleteComment(p post.Post, c post.Comment, u post.User) bool {
	isCommentAuthor := c.Author.Id == u.Id
	isPostAuthor := p.Author.Id == u.Id
	return isCommentAuthor || isPostAuthor || u.Admin
}

func PermissionsOnDeletePost(p post.Post, u post.User) bool {
	isPostAuthor := p.Author.Id == u.Id
	return isPostAuthor || u.Admin
}
