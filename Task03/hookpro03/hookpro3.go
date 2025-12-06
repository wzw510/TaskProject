package hookpro03

import (
	"fmt"
	"gorm.io/gorm"
)

/*
钩子函数
继续使用博客系统的模型。
要求 ：
为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。
*/

type User struct {
	gorm.Model
	Name      string
	PostCount int
	Posts     []Post `gorm:foreignKey:UserId`
}

type Post struct {
	gorm.Model
	Title        string
	UserId       int
	CommentCount string
	Comment      []Comment `gorm:foreignKey:PostId`
	User         User      `gorm:"foreignKey:UserId"` // 添加反向关联
}

type Comment struct {
	gorm.Model
	PostId  int
	Content string
	Post    Post `gorm:"foreignKey:PostId"` // 添加反向关联
}

func (p *Post) After
Create(tx *gorm.DB) (err error) {

	result := tx.Model(&User{}).
		Where("id = ?", p.UserId).
		Update("post_count", gorm.Expr("post_count + ?", 1))

	if result.Error != nil {
		return fmt.Errorf("更新用户文章计数失败: %v", result.Error)
	}
	fmt.Printf("✅ 用户(ID:%d)的文章计数+1\n", p.UserId)
	return nil

	/*	user := User{}
		tx.Where("ID = ?", p.UserId).Find(&user)
		user.PostCount = user.PostCount + 1
		tx.Save(&user)
		return*/
	//db.Model(hookpro01.User{}).Where("ID = ?", p.User.ID).Update(user, p.User.ID)
}

func (c *Comment) AfterDelete(tx *gorm.DB) (err error) {

	var commentCount int64
	tx.Model(&Comment{}).Where("post_id = ?", c.PostId).Count(&commentCount)
	if commentCount == 0 {
		result := tx.Model(&Post{}).Where("id = ?", c.PostId).Update("comment_count", 0)

		if result.Error != nil {
			return fmt.Errorf("更新文章评论状态失败: %v", result.Error)
		}
		fmt.Printf("✅ 文章(ID:%d)已无评论，评论数清零\n", c.PostId)
	}
	return nil
	/*
		post := Post{}
		tx.Where("ID = ?", c.PostId).Find(&post)
		if len(post.Comment) == 0 {
			post.CommentCount = "无评论"
		}
		tx.Save(&post)
		return*/
	//db.Model(hookpro01.User{}).Where("ID = ?", p.User.ID).Update(user, p.User.ID)
}

func Run(db *gorm.DB) {

	/*	post := Post{
			Title: "新增的博客",
			Comment: []Comment{
				{Content: "111！"},
				{Content: "222。"},
			},
			UserId: 3,
		}
		db.Create(&post)*/
	/*	comments := []Comment{}
		db.Where("post_id = ?", 18).Find(&comments)
		for _, comment := range comments {
			db.Delete(&comment)
		}*/
	//db.Where("post_id = ?", 18).Delete(&Comment{})

	comments := []Comment{}
	db.Where("post_id = ?", 18).Find(&comments)
	for _, comment := range comments {
		db.Delete(&comment) // 这会触发 AfterDelete 钩子
	}
}
