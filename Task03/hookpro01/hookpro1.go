package hookpro01

import (
	"gorm.io/gorm"
)

/*
模型定义
假设你要开发一个博客系统，有以下几个实体： User （用户）、 Post （文章）、 Comment （评论）。
要求 ：
使用Gorm定义 User 、 Post 和 Comment 模型，其中 User 与 Post 是一对多关系（一个用户可以发布多篇文章）， Post 与 Comment 也是一对多关系（一篇文章可以有多个评论）。
编写Go代码，使用Gorm创建这些模型对应的数据库表。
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

func (p *Post) AfterCreate(db *gorm.DB) (err error) {
	user := User{}
	db.Where("ID = ?", p.User.ID).Find(&user)
	user.PostCount = user.PostCount + 1
	db.Save(&user)
	return
	//db.Model(hookpro01.User{}).Where("ID = ?", p.User.ID).Update(user, p.User.ID)
}

func Run(db *gorm.DB) {
	db.AutoMigrate(&User{}, &Post{}, &Comment{})

	/*user := User{
		Name: "张三",
		Posts: []Post{
			{
				Title: "我的第一篇博客",
				Comment: []Comment{
					{Content: "写得真棒！"},
					{Content: "期待下一篇。"},
				},
			},
			{
				Title: "GORM学习笔记",
				Comment: []Comment{
					{Content: "很实用的教程。"},
				},
			},
		},
	}
	result := db.Create(&user)

	if result.Error != nil {
		log.Fatalf("嵌套创建失败: %v", result.Error)
	}
	fmt.Printf("用户 '%s' 及其所有文章、评论创建成功！\n", user.Name)*/

	// 定义多个测试用户
	/*users := []User{
		{
			Name: "张三",
			Posts: []Post{
				{
					Title: "Go语言入门指南",
					Comment: []Comment{
						{Content: "非常适合初学者的教程！"},
						{Content: "示例代码很清晰，容易理解。"},
						{Content: "期待看到更多高级主题。"},
					},
				},
				{
					Title: "GORM实战技巧分享",
					Comment: []Comment{
						{Content: "解决了我在关联查询中的困惑。"},
						{Content: "性能优化的部分很有启发。"},
					},
				},
				{
					Title: "微服务架构设计思考",
					Comment: []Comment{
						{Content: "架构图画得很专业。"},
						{Content: "在实际项目中应用了这些设计模式。"},
						{Content: "有没有更多关于服务发现的例子？"},
					},
				},
			},
		},
		{
			Name: "李四",
			Posts: []Post{
				{
					Title: "Web开发最佳实践",
					Comment: []Comment{
						{Content: "安全性建议很实用。"},
						{Content: "性能优化部分可以再详细些。"},
					},
				},
				{
					Title: "数据库优化策略",
					Comment: []Comment{
						{Content: "索引优化讲得很透彻。"},
						{Content: "我们公司最近也在做类似优化。"},
						{Content: "分区表的例子能再多一些吗？"},
					},
				},
			},
		},
		{
			Name: "王五",
			Posts: []Post{
				{
					Title: "Docker容器化部署",
					Comment: []Comment{
						{Content: "Docker Compose的配置示例很详细。"},
						{Content: "在生产环境需要注意哪些问题？"},
					},
				},
				{
					Title: "Redis缓存应用实践",
					Comment: []Comment{
						{Content: "缓存穿透和雪崩的解决方案很实用。"},
						{Content: "集群部署部分可以再展开讲讲。"},
					},
				},
				{
					Title: "消息队列选型对比",
					Comment: []Comment{
						{Content: "Kafka和RabbitMQ的对比很清晰。"},
						{Content: "我们项目正在考虑使用RocketMQ。"},
					},
				},
				{
					Title: "系统监控与告警",
					Comment: []Comment{
						{Content: "Prometheus+Grafana的组合确实强大。"},
						{Content: "告警规则配置的经验值得借鉴。"},
					},
				},
			},
		},
		{
			Name: "赵六",
			Posts: []Post{
				{
					Title: "前端框架学习路线",
					Comment: []Comment{
						{Content: "Vue和React的对比分析很到位。"},
						{Content: "TypeScript的加入确实提高了开发效率。"},
					},
				},
			},
		},
		{
			Name: "钱七",
			Posts: []Post{
				{
					Title: "算法与数据结构",
					Comment: []Comment{
						{Content: "动态规划的讲解很清晰。"},
						{Content: "图算法部分可以再深入一些。"},
						{Content: "刷题经验很有帮助！"},
					},
				},
				{
					Title: "系统设计面试准备",
					Comment: []Comment{
						{Content: "设计Twitter的例子很经典。"},
						{Content: "如何评估系统容量这部分很实用。"},
					},
				},
			},
		},
	}
	db.Create(&users)*/
}
