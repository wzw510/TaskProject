package hookpro03

import (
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

func (p *Post) AfterCreate(tx *gorm.DB) (err error) {
	user := User{}
	tx.Where("ID = ?", p.UserId).Find(&user)
	user.PostCount = user.PostCount + 1
	tx.Save(&user)
	return
}

func (c *Comment) AfterDelete(tx *gorm.DB) (err error) {

	post := Post{}
	tx.Where("ID = ?", c.PostId).Find(&post)
	if len(post.Comment) == 0 {
		post.CommentCount = "无评论"
	}
	tx.Save(&post)
	return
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
	comments := []Comment{}
	db.Where("post_id = ?", 18).Find(&comments)
	for _, comment := range comments {
		db.Delete(&comment)
	}
	//db.Where("post_id = ?", 18).Delete(&Comment{})
}
