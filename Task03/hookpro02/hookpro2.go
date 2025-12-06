package hookpro02

import (
	"TaskProject/Task03/hookpro01"
	"fmt"
	"gorm.io/gorm"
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
	post := &hookpro01.Post{}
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
	fmt.Printf("  创建时间: %s\n", post.CreatedAt.Format("2006-01-02"))

}
