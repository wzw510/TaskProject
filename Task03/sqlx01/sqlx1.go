package sqlx01

import (
	"fmt"
	"gorm.io/gorm"
)

/*
使用SQL扩展库进行查询
假设你已经使用Sqlx连接到一个数据库，并且有一个 employees 表，包含字段 id 、 name 、 department 、 salary 。
要求 ：
编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中。
*/

type Employees struct {
	gorm.Model
	Name       string
	Department string
	Salary     int
}

func Run(db *gorm.DB) {
	/*	db.AutoMigrate(&Employees{})

		employees := []Employees{
			{Name: "张三", Department: "技术部", Salary: 15000},
			{Name: "李四", Department: "技术部", Salary: 18000},
			{Name: "王五", Department: "技术部", Salary: 22000},
			{Name: "赵六", Department: "市场部", Salary: 12000},
			{Name: "钱七", Department: "市场部", Salary: 10000},
			{Name: "孙八", Department: "技术部", Salary: 25000},
			{Name: "周九", Department: "人事部", Salary: 8000},
			{Name: "吴十", Department: "技术部", Salary: 30000},
		}

		db.Create(&employees)*/

	//编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
	/*employees := []*Employees{}
	db.Debug().Find(&employees)
	for i, emp := range employees {
		fmt.Printf("  %d. ID: %d, 姓名: %s, 工资: %d\n",
			i+1, emp.ID, emp.Name, emp.Salary)
	}*/

	//编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中。
	employees := Employees{}
	db.Debug().Order("Salary desc").First(&employees)
	fmt.Println("employees = ", employees)
	//fmt.Printf("employees = %+v\n", employees)
}
