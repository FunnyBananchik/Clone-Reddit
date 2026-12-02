package post

import (
	"errors"
	"log/slog"
	"sync"
	"time"
)

var (
	ErrorNoPost    = errors.New("post not found")
	ErrorNoComment = errors.New("comment not found")
)

type Repository struct {
	posts []Post
	mu    sync.RWMutex
	l     *slog.Logger
}

func NewRepository(logger *slog.Logger) *Repository {
	posts := []Post{
		{
			Id:               "507f1f77bcf86cd799439014",
			Title:            "Learning Go",
			Category:         "programming",
			Type:             "text",
			Text:             "What are your favorite resources for learning Go?",
			Author:           User{Id: "507f1f77bcf86cd799439011", Name: "alice"},
			Score:            1,
			Votes:            []Vote{{User: "507f1f77bcf86cd799439011", Vote: 1}},
			Comments:         []Comment{},
			Created:          time.Date(2026, time.November, 2, 12, 10, 0, 0, time.UTC),
			Views:            0,
			UpvotePercentage: 100,
		},
		{
			Id:               "507f1f77bcf86cd799439012",
			Title:            "The Go programming language",
			Category:         "programming",
			Type:             "link",
			URL:              "https://go.dev/",
			Author:           User{Id: "507f1f77bcf86cd799439011", Name: "alice"},
			Score:            5,
			Votes:            []Vote{{User: "507f1f77bcf86cd799439011", Vote: 1}},
			Comments:         []Comment{},
			Created:          time.Date(2026, time.November, 2, 12, 20, 0, 0, time.UTC),
			Views:            0,
			UpvotePercentage: 100,
		},
	}
	return &Repository{posts: posts, l: logger}
}
func (list *Repository) GetPosts() []Post {
	if list == nil {
		return []Post{}
	}
	list.mu.RLock()
	defer list.mu.RUnlock()
	res := make([]Post, len(list.posts))
	copy(res, list.posts)
	return res
}

func (list *Repository) Count() int {
	list.mu.RLock()
	defer list.mu.RUnlock()
	return len(list.posts)
}

func (list *Repository) GetPostId(targetId string) (Post, error) {
	list.mu.Lock()
	defer list.mu.Unlock()
	for i, post := range list.posts {
		if post.Id == targetId {
			list.posts[i].Views++
			return list.posts[i], nil
		}
	}
	return Post{}, ErrorNoPost
}

func (list *Repository) GetPostCategory(targetCat string) []Post {
	list.mu.RLock()
	defer list.mu.RUnlock()
	res := make([]Post, 0)
	for _, post := range list.posts {
		if post.Category == targetCat {
			res = append(res, post)
		}
	}
	return res
}

func (list *Repository) CreatePost(p Post) Post {
	list.mu.Lock()
	defer list.mu.Unlock()
	list.posts = append(list.posts, p)
	return p
}

func (list *Repository) GetPostsByUser(username string) []Post {
	list.mu.RLock()
	defer list.mu.RUnlock()
	posts := make([]Post, 0)
	for _, val := range list.posts {
		if val.Author.Name == username {
			posts = append(posts, val)
		}
	}
	return posts
}

func (list *Repository) CreateComment(comment Comment, idPost string) (Post, error) {
	list.mu.Lock()
	defer list.mu.Unlock()
	for i, p := range list.posts {
		if p.Id == idPost {
			list.posts[i].Comments = append(list.posts[i].Comments, comment)
			return list.posts[i], nil
		}
	}
	return Post{}, ErrorNoPost
}

func (list *Repository) DeleteComment(idComment, idPost string) (Post, error) {
	list.mu.Lock()
	defer list.mu.Unlock()
	for i, p := range list.posts {
		if p.Id == idPost {
			for j, c := range p.Comments {
				if c.Id == idComment {
					list.posts[i].Comments = append(list.posts[i].Comments[:j], list.posts[i].Comments[j+1:]...)
					return list.posts[i], nil
				}
			}
			return Post{}, ErrorNoComment
		}
	}
	return Post{}, ErrorNoPost
}

func (list *Repository) GetPost(idPost string) Post {
	list.mu.RLock()
	defer list.mu.RUnlock()
	for _, post := range list.posts {
		if post.Id == idPost {
			return post
		}
	}
	return Post{}
}

func (list *Repository) GetComment(idPost, idComment string) Comment {
	list.mu.RLock()
	defer list.mu.RUnlock()
	for _, post := range list.posts {
		if post.Id == idPost {
			for _, c := range post.Comments {
				if c.Id == idComment {
					return c
				}
			}
		}
	}
	return Comment{}
}

func (list *Repository) UpdateVotes(idPost, idUser string, ind int) (Post, error) {
	list.mu.Lock()
	defer list.mu.Unlock()
	voteIndex := -1
	for i, p := range list.posts {
		if p.Id == idPost {
			for j, v := range p.Votes {
				if v.User == idUser {
					voteIndex = j
					break
				}
			}
			if ind != 0 {
				if voteIndex != -1 {
					list.posts[i].Votes[voteIndex].Vote = ind
				} else {
					list.posts[i].Votes = append(list.posts[i].Votes, Vote{User: idUser, Vote: ind})
				}
			} else {
				if voteIndex != -1 {
					list.posts[i].Votes = append(list.posts[i].Votes[:voteIndex], list.posts[i].Votes[voteIndex+1:]...)
				}
			}
			s, per := UpdateScoreAndUpvotePercentage(list.posts[i].Votes)
			list.posts[i].Score = s
			list.posts[i].UpvotePercentage = per
			return list.posts[i], nil
		}
	}
	return Post{}, ErrorNoPost
}

func UpdateScoreAndUpvotePercentage(votes []Vote) (int, int) {
	countPositive := 0
	newScore := 0
	newPercentage := 0
	for _, val := range votes {
		if val.Vote == 1 {
			countPositive++
		}
		newScore += val.Vote
	}
	if len(votes) > 0 {
		newPercentage = 100 * countPositive / len(votes)
	}
	return newScore, newPercentage
}

func (list *Repository) DeletePost(idPost string) error {
	list.mu.Lock()
	defer list.mu.Unlock()
	for i, p := range list.posts {
		if p.Id == idPost {
			list.posts = append(list.posts[:i], list.posts[i+1:]...)
			return nil
		}
	}
	return ErrorNoPost
}
