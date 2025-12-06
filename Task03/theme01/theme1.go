package theme01

import (
	"fmt"
	"gorm.io/gorm"
	"log"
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

// ===================== 1. 插入数据 =====================
func insertStudent(db *gorm.DB) {
	fmt.Println("\n方法1: 使用 Create 方法")
	student1 := Student{
		Name:  "张三",
		Age:   20,
		Grade: "三年级",
	}
	result := db.Create(&student1)
	if result.Error != nil {
		log.Println("插入失败:", result.Error)
	} else {
		fmt.Printf("插入成功，ID: %d\n", student1.ID)
	}

	fmt.Println("\n方法2: 使用 Create 批量插入")
	students := []Student{
		{Name: "李四", Age: 19, Grade: "二年级"},
		{Name: "王五", Age: 21, Grade: "三年级"},
		{Name: "赵六", Age: 17, Grade: "一年级"}, // 年龄小于18，用于后面的查询
		{Name: "钱七", Age: 14, Grade: "一年级"}, // 年龄小于15，用于后面的删除
	}
	db.Create(&students)
	fmt.Printf("批量插入 %d 条记录\n", len(students))

	fmt.Println("\n方法3: 使用 SQL 语句直接插入")
	db.Exec("INSERT INTO students (name, age, grade) VALUES (?, ?, ?)",
		"孙八", 22, "四年级")
	fmt.Println("SQL 插入完成")

	fmt.Println("\n方法4: 使用 Map 插入")
	db.Model(&Student{}).Create(map[string]interface{}{
		"name":  "周九",
		"age":   23,
		"grade": "五年级",
	})
	fmt.Println("Map 插入完成")

	fmt.Println("\n方法5: 使用 Select 指定字段插入")
	student5 := Student{
		Name:  "吴十",
		Age:   24,
		Grade: "六年级",
	}
	// 只插入 Name 和 Age 字段，Grade 会被忽略
	db.Select("Name", "Age").Create(&student5)
	fmt.Printf("选择性插入完成，ID: %d\n", student5.ID)

	// 查看所有数据
	var allStudents []Student
	db.Find(&allStudents)
	fmt.Printf("\n当前共有 %d 名学生:\n", len(allStudents))
	for _, s := range allStudents {
		fmt.Printf("  ID: %d, 姓名: %s, 年龄: %d, 年级: %s\n",
			s.ID, s.Name, s.Age, s.Grade)
	}
}

// ===================== 2. 查询数据 =====================
func queryStudents(db *gorm.DB) {
	fmt.Println("\n方法1: 使用 Where + Find (最常用)")
	var students1 []Student
	db.Where("age > ?", 18).Find(&students1)
	fmt.Println("年龄大于18的学生:")
	for _, s := range students1 {
		fmt.Printf("  %s (年龄: %d, 年级: %s)\n", s.Name, s.Age, s.Grade)
	}

	fmt.Println("\n方法2: 使用原生 SQL 查询")
	var students2 []Student
	db.Raw("SELECT * FROM students WHERE age > ?", 18).Scan(&students2)
	fmt.Println("原生SQL查询结果:")
	for _, s := range students2 {
		fmt.Printf("  %s (年龄: %d)\n", s.Name, s.Age)
	}

	fmt.Println("\n方法3: 链式查询")
	var students3 []Student
	db.Model(&Student{}).
		Select("name, age").
		Where("age > ?", 18).
		Order("age DESC").
		Find(&students3)
	fmt.Println("链式查询（按年龄降序）:")
	for _, s := range students3 {
		fmt.Printf("  %s (年龄: %d)\n", s.Name, s.Age)
	}

	fmt.Println("\n方法4: 使用结构体作为查询条件")
	var students4 []Student
	condition := Student{Age: 20} // 这里 Age 需要大于0
	db.Where(&condition).Find(&students4)
	fmt.Println("年龄等于20的学生:")
	for _, s := range students4 {
		fmt.Printf("  %s\n", s.Name)
	}

	fmt.Println("\n方法5: 查询单条记录")
	var student Student
	// First: 按主键排序获取第一条
	db.Where("age > ?", 18).First(&student)
	fmt.Printf("第一条记录: %s\n", student.Name)

	// Take: 随机获取一条
	db.Where("age > ?", 18).Take(&student)
	fmt.Printf("随机一条: %s\n", student.Name)

	// Last: 获取最后一条
	db.Where("age > ?", 18).Last(&student)
	fmt.Printf("最后一条: %s\n", student.Name)

	fmt.Println("\n方法6: 查询特定字段")
	var names []string
	db.Model(&Student{}).
		Where("age > ?", 18).
		Pluck("name", &names)
	fmt.Println("只查询姓名:", names)

	fmt.Println("\n方法7: 计数和判断")
	var count int64
	db.Model(&Student{}).Where("age > ?", 18).Count(&count)
	fmt.Printf("年龄大于18的学生人数: %d\n", count)

	// 判断是否存在
	exists := db.Where("age > ?", 18).First(&Student{}).RowsAffected > 0
	fmt.Printf("是否存在年龄大于18的学生: %v\n", exists)
}

// ===================== 3. 更新数据 =====================
func updateStudent(db *gorm.DB) {
	fmt.Println("\n方法1: Save 方法（更新所有字段）")
	// 先查询出张三
	var zhangSan Student
	db.Where("name = ?", "张三").First(&zhangSan)

	if zhangSan.ID > 0 {
		zhangSan.Grade = "四年级"
		db.Save(&zhangSan) // Save 会更新所有字段
		fmt.Printf("已更新 %s 的年级为: %s\n", zhangSan.Name, zhangSan.Grade)
	}

	fmt.Println("\n方法2: Update 方法（更新单个字段）")
	// 更新单个字段
	result := db.Model(&Student{}).
		Where("name = ?", "张三").
		Update("grade", "四年级")
	fmt.Printf("Update 方法影响了 %d 条记录\n", result.RowsAffected)

	fmt.Println("\n方法3: Updates 方法（更新多个字段）")
	// 更新多个字段
	db.Model(&Student{}).
		Where("name = ?", "张三").
		Updates(Student{Grade: "四年级", Age: 21})
	fmt.Println("已更新多个字段")

	fmt.Println("\n方法4: Updates 使用 Map")
	// 使用 Map 更新
	db.Model(&Student{}).
		Where("name = ?", "张三").
		Updates(map[string]interface{}{
			"grade": "四年级",
			"age":   22,
		})
	fmt.Println("使用 Map 更新完成")

	fmt.Println("\n方法5: 使用 SQL 语句更新")
	db.Exec("UPDATE students SET grade = ? WHERE name = ?", "四年级", "张三")
	fmt.Println("SQL 更新完成")

	fmt.Println("\n方法6: 更新所有记录")
	// 将所有学生的年龄加1
	db.Model(&Student{}).Update("age", gorm.Expr("age + ?", 1))
	fmt.Println("所有学生年龄加1")

	// 验证更新结果
	var updatedStudent Student
	db.Where("name = ?", "张三").First(&updatedStudent)
	fmt.Printf("验证: %s 现在的年级是: %s, 年龄: %d\n",
		updatedStudent.Name, updatedStudent.Grade, updatedStudent.Age)
}

// ===================== 4. 删除数据 =====================
func deleteStudents(db *gorm.DB) {
	fmt.Println("\n删除前的数据:")
	var beforeDelete []Student
	db.Find(&beforeDelete)
	for _, s := range beforeDelete {
		fmt.Printf("  %s (年龄: %d)\n", s.Name, s.Age)
	}

	fmt.Println("\n方法1: Delete 方法（软删除）")
	// 注意：如果模型有 DeletedAt 字段，这是软删除
	result := db.Where("age < ?", 15).Delete(&Student{})
	fmt.Printf("删除了 %d 条记录\n", result.RowsAffected)

	fmt.Println("\n方法2: 使用 Unscoped 进行物理删除")
	// 物理删除（永久删除）
	db.Unscoped().Where("age < ?", 15).Delete(&Student{})
	fmt.Println("物理删除完成")

	fmt.Println("\n方法3: 删除单条记录")
	// 先找到要删除的记录
	var studentToDelete Student
	db.Where("name = ?", "钱七").First(&studentToDelete)
	if studentToDelete.ID > 0 {
		db.Delete(&studentToDelete)
		fmt.Printf("已删除学生: %s\n", studentToDelete.Name)
	}

	fmt.Println("\n方法4: 使用 SQL 语句删除")
	db.Exec("DELETE FROM students WHERE age < ?", 15)
	fmt.Println("SQL 删除完成")

	fmt.Println("\n方法5: 批量删除（根据主键）")
	// 假设我们知道要删除的ID
	db.Delete(&Student{}, []int{1, 2, 3}) // 删除ID为1,2,3的记录
	fmt.Println("批量删除完成")

	fmt.Println("\n删除后的数据:")
	var afterDelete []Student
	db.Find(&afterDelete)
	if len(afterDelete) == 0 {
		fmt.Println("  没有数据")
	} else {
		for _, s := range afterDelete {
			fmt.Printf("  %s (年龄: %d)\n", s.Name, s.Age)
		}
	}
}

// ===================== 5. 综合示例 =====================
func comprehensiveExample(db *gorm.DB) {
	fmt.Println("\n📚 学生管理系统综合示例")

	// 清空表，重新开始
	db.Exec("DELETE FROM students")

	// 1. 批量添加测试数据
	fmt.Println("\n1. 添加初始数据:")
	initialStudents := []Student{
		{Name: "小明", Age: 18, Grade: "高三"},
		{Name: "小红", Age: 17, Grade: "高二"},
		{Name: "小刚", Age: 19, Grade: "大一"},
		{Name: "小丽", Age: 16, Grade: "高一"},
		{Name: "小强", Age: 20, Grade: "大二"},
	}
	db.Create(&initialStudents)

	// 2. 查询并显示所有学生
	fmt.Println("\n2. 所有学生列表:")
	var allStudents []Student
	db.Find(&allStudents)
	displayStudents(allStudents)

	// 3. 查询成年学生（年龄>=18）
	fmt.Println("\n3. 成年学生（年龄>=18）:")
	var adultStudents []Student
	db.Where("age >= ?", 18).Find(&adultStudents)
	displayStudents(adultStudents)

	// 4. 更新小红的年级
	fmt.Println("\n4. 更新小红的年级为'高三':")
	db.Model(&Student{}).
		Where("name = ?", "小红").
		Update("grade", "高三")

	// 5. 按年龄排序
	fmt.Println("\n5. 按年龄排序:")
	var sortedStudents []Student
	db.Order("age DESC").Find(&sortedStudents)
	displayStudents(sortedStudents)

	// 6. 分页查询
	fmt.Println("\n6. 分页查询（每页2条，第1页）:")
	var page1Students []Student
	db.Limit(2).Offset(0).Find(&page1Students)
	displayStudents(page1Students)

	fmt.Println("分页查询（每页2条，第2页）:")
	var page2Students []Student
	db.Limit(2).Offset(2).Find(&page2Students)
	displayStudents(page2Students)

	// 7. 统计信息
	fmt.Println("\n7. 统计信息:")
	var totalCount, adultCount, avgAge float64
	//db.Model(&Student{}).Count(&totalCount)
	//db.Model(&Student{}).Where("age >= ?", 18).Count(&adultCount)
	db.Model(&Student{}).Select("AVG(age)").Scan(&avgAge)

	fmt.Printf("学生总数: %.0f\n", totalCount)
	fmt.Printf("成年学生数: %.0f\n", adultCount)
	fmt.Printf("平均年龄: %.1f\n", avgAge)

	// 8. 事务操作：同时更新多个学生
	fmt.Println("\n8. 事务操作：将所有学生年龄加1")
	tx := db.Begin()

	if err := tx.Model(&Student{}).Update("age", gorm.Expr("age + ?", 1)).Error; err != nil {
		tx.Rollback()
		fmt.Println("更新失败:", err)
		return
	}

	// 模拟一个错误情况
	// if err := tx.Model(&models.Student{}).Update("invalid_column", "value").Error; err != nil {
	//     tx.Rollback()
	//     fmt.Println("更新失败，已回滚")
	//     return
	// }

	tx.Commit()
	fmt.Println("事务提交成功")

	// 显示最终结果
	fmt.Println("\n9. 最终学生列表:")
	var finalStudents []Student
	db.Find(&finalStudents)
	displayStudents(finalStudents)
}

// 辅助函数：显示学生列表
func displayStudents(students []Student) {
	if len(students) == 0 {
		fmt.Println("  没有学生数据")
		return
	}

	fmt.Println("  ID | 姓名 | 年龄 | 年级")
	fmt.Println("  ---|------|------|------")
	for _, s := range students {
		fmt.Printf("  %2d | %s | %2d | %s\n",
			s.ID, s.Name, s.Age, s.Grade)
	}
}
