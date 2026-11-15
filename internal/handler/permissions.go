package handler

import "redditclone/internal/post"

func PermissionsOnDeleteComment(p post.Post, c post.Comment, u post.User) bool {
	if p.Id != "" && c.Id != "" {
		isCommentAuthor := c.Author.Id == u.Id
		isPostAuthor := p.Author.Id == u.Id
		return isCommentAuthor || isPostAuthor || u.Admin
	}
	return u.Admin
}
