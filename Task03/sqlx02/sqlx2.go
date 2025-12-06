package sqlx02

import (
	"fmt"
	"gorm.io/gorm"
)

/*
实现类型安全映射
假设有一个 books 表，包含字段 id 、 title 、 author 、 price 。
要求 ：
定义一个 Book 结构体，包含与 books 表对应的字段。
编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全。
*/

type Book struct {
	gorm.Model
	Title  string
	Author string
	Price  int
}

func Run(db *gorm.DB) {
	/*db.AutoMigrate(&Book{})

	// 插入测试数据
	books := []Book{
		{
			Title:  "Go语言编程",
			Author: "许式伟",
			Price:  89,
		},
		{
			Title:  "Go Web编程",
			Author: "谢孟军",
			Price:  69,
		},
		{
			Title:  "Go并发编程实战",
			Author: "郝林",
			Price:  99,
		},
		{
			Title:  "Go语言高级编程",
			Author: "柴树杉",
			Price:  45.00,
		},
		{
			Title:  "Go语言从入门到精通",
			Author: "王硕",
			Price:  55.00,
		},
		{
			Title:  "深入理解Go",
			Author: "柴树杉",
			Price:  120.00,
		},
		{
			Title:  "Go语言设计模式",
			Author: "郑兆雄",
			Price:  75.00,
		},
		{
			Title:  "Go微服务实战",
			Author: "刘丹冰",
			Price:  88.00,
		},
	}
	db.Create(&books)*/

	books := []*Book{}
	db.Where("price > ?", 50).Find(&books)
	for i, book := range books {
		fmt.Printf("books[%d] = %+v\n", i, book)
	}
}
