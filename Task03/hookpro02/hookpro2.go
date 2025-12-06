package hookpro02

import (
	"TaskProject/Task03/hookpro01"
	"fmt"
	"gorm.io/gorm"
	"log"
)

/*
关联查询
基于上述博客系统的模型定义。
要求 ：
编写Go代码，使用Gorm查询某个用户发布的所有文章及其对应的评论信息。
编写Go代码，使用Gorm查询评论数量最多的文章信息。
*/

func Run(db *gorm.DB) {

	/*	user := &hookpro01.User{}
		db.Model(&hookpro01.User{}).Where("name = ?", "李四").Preload("Posts.Comment").Find(&user)
		fmt.Println("user = ", user)*/

	/*	users := []hookpro01.User{}
		db.Where("name LIKE ?", "%张%").Preload("Posts.Comment").Find(&users)
		for _, user := range users {
			totalComments := 0
			for _, post := range user.Posts {
				totalComments += len(post.Comment)
			}
			fmt.Printf("  - %s: %d篇文章，%d条评论\n",
				user.Name, len(user.Posts), totalComments)
		}*/
	/*	post := &hookpro01.Post{}
		subQuery := db.Model(hookpro01.Comment{}).
			Select("post_id,COUNT(*) as comment_count").
			Group("post_id").
			Order("comment_count DESC").
			Limit(1)

		db.Table("(?) as c", subQuery).
			Joins("INNER JOIN posts on post_id = c.post_id").
			Preload("Users").
			Preload("Comments", func(db *gorm.DB) *gorm.DB {
				return db.Order("created_at DESC").Limit(5)
			}).First(&post)

		fmt.Printf("  最热文章: 《%s》\n", post.Title)
		fmt.Printf("  作者: %s\n", post.User.Name)
		fmt.Printf("  评论数量: %d\n", len(post.Comment))
		fmt.Printf("  创建时间: %s\n", post.CreatedAt.Format("2006-01-02"))*/

	// 定义结果结构体
	type Result struct {
		PostID       uint   `gorm:"column:post_id"`
		Title        string `gorm:"column:title"`
		AuthorName   string `gorm:"column:author_name"`
		CommentCount int    `gorm:"column:comment_count"`
	}

	var result Result

	// 单次JOIN查询，性能最好
	err := db.Table("posts").
		Select(`
            posts.id as post_id,
            posts.title,
            users.name as author_name,
            COUNT(comments.id) as comment_count
        `).
		Joins("LEFT JOIN users ON users.id = posts.user_id").
		Joins("LEFT JOIN comments ON comments.post_id = posts.id").
		Group("posts.id, posts.title, users.name").
		Order("comment_count DESC").
		First(&result).Error

	if err != nil {
		log.Printf("查询失败: %v\n", err)
		return
	}

	fmt.Printf("  最热文章ID: %d\n", result.PostID)
	fmt.Printf("  标题: 《%s》\n", result.Title)
	fmt.Printf("  作者: %s\n", result.AuthorName)
	fmt.Printf("  评论数: %d\n", result.CommentCount)

	// 如果需要获取完整的Post对象，可以再查询一次
	var fullPost hookpro01.Post
	db.Preload("User").Preload("Comment").First(&fullPost, result.PostID)
	fmt.Printf("  最热文章: 《%s》\n", fullPost.Title)
	fmt.Printf("  作者: %s\n", fullPost.User.Name)
	fmt.Printf("  评论数: %d\n", len(fullPost.Comment))
	//fmt.Printf("  完整内容: %s...\n", truncateString(fullPost.Title, 50))

	/*var postID int

	db.Table("Comments").Select("post_id").Group("post_id").Order("COUNT(*) DESC").Limit(1).Pluck("post_id", &postID)
	// 再查询完整的文章信息
	var post hookpro01.Post
	db.Preload("User").Preload("Comment").First(&post, postID)
	fmt.Printf("  最热文章: 《%s》\n", post.Title)
	fmt.Printf("  作者: %s\n", post.User.Name)
	fmt.Printf("  评论数: %d\n", len(post.Comment))*/
}
