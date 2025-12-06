package theme01

import (
	"gorm.io/gorm"
)

/*
基本CRUD操作
假设有一个名为 students 的表，包含字段 id （主键，自增）、 name （学生姓名，字符串类型）、 age （学生年龄，整数类型）、 grade （学生年级，字符串类型）。
要求 ：
编写SQL语句向 students 表中插入一条新记录，学生姓名为 "张三"，年龄为 20，年级为 "三年级"。
编写SQL语句查询 students 表中所有年龄大于 18 岁的学生信息。
编写SQL语句将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"。
编写SQL语句删除 students 表中年龄小于 15 岁的学生记录。
*/

type Student struct {
	gorm.Model
	Name  string
	Age   int
	Grade string
}

func Run(db *gorm.DB) {
	//1.编写SQL语句向 students 表中插入一条新记录，学生姓名为 "张三"，年龄为 20，年级为 "三年级"
	/*	db.AutoMigrate(&Student{})*/

	/*	student := Student{Name: "李四", Age: 14, Grade: "三年级"}
		db.Create(&student)*/

	//编写SQL语句查询 students 表中所有年龄大于 18 岁的学生信息。
	/*	students := []*Student{}
		result := db.Debug().Where("Age > ?", 18).Find(&students)
		fmt.Println("result.Error = ", result.Error)
		fmt.Println("result.RowsAffected = ", result.RowsAffected)
		for i, student := range students {
			fmt.Printf("students[%d] = %+v\n", i, student)
		}*/

	//编写SQL语句将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"。
	//db.Model(&Student{}).Where("Name = ?", "张三").Update("Grade", "四年级")

	//编写SQL语句删除 students 表中年龄小于 15 岁的学生记录。
	db.Debug().Where("Age < ?", 15).Delete(&Student{})
}
