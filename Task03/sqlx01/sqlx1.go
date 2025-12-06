package sqlx01

import (
	"database/sql"
	"fmt"
	"github.com/jmoiron/sqlx"
	"gorm.io/gorm"
	"log"
	"os"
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

// 初始化数据库表和数据
func initDatabase(db *sqlx.DB) {
	// 创建表
	createTableSQL := `
    CREATE TABLE IF NOT EXISTS employees (
        id INT AUTO_INCREMENT PRIMARY KEY,
        name VARCHAR(100) NOT NULL,
        department VARCHAR(50) NOT NULL,
        salary INT NOT NULL,
        INDEX idx_department (department),
        INDEX idx_salary (salary)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`

	_, err := db.Exec(createTableSQL)
	if err != nil {
		log.Fatal("创建表失败:", err)
	}

	// 清空表（为了测试）
	db.Exec("TRUNCATE TABLE employees")

	// 插入测试数据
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

	// 批量插入数据
	for _, emp := range employees {
		query := `INSERT INTO employees (name, department, salary) VALUES (?, ?, ?)`
		db.MustExec(query, emp.Name, emp.Department, emp.Salary)
	}

	fmt.Printf("✅ 插入了 %d 条测试数据\n", len(employees))
}

// ==================== 问题1: 查询技术部的所有员工 ====================
func queryTechEmployees(db *sqlx.DB) {
	// 方法1: 使用 Get 和 Select (最常用)
	fmt.Println("\n方法1: 使用 Select 查询切片")
	var employees1 []Employees
	query1 := `SELECT * FROM employees WHERE department = ?`
	err := db.Select(&employees1, query1, "技术部")
	if err != nil {
		log.Printf("查询失败: %v\n", err)
		return
	}

	fmt.Printf("技术部共有 %d 名员工:\n", len(employees1))
	for i, emp := range employees1 {
		fmt.Printf("  %d. ID: %d, 姓名: %s, 工资: %d\n",
			i+1, emp.ID, emp.Name, emp.Salary)
	}

	// 方法2: 使用 NamedQuery (命名参数)
	fmt.Println("\n方法2: 使用 NamedQuery 和命名参数")
	var employees2 []Employees
	query2 := `SELECT * FROM employees WHERE department = :dept`

	rows, err := db.NamedQuery(query2, map[string]interface{}{
		"dept": "技术部",
	})
	if err != nil {
		log.Printf("NamedQuery 失败: %v\n", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var emp Employees
		rows.StructScan(&emp)
		employees2 = append(employees2, emp)
	}

	fmt.Printf("技术部员工(使用NamedQuery): %d 名\n", len(employees2))
	for _, emp := range employees2 {
		fmt.Printf("  - %s (工资: %d)\n", emp.Name, emp.Salary)
	}

	// 方法3: 使用 Queryx (手动扫描)
	fmt.Println("\n方法3: 使用 Queryx 手动扫描")
	var employees3 []Employees
	query3 := `SELECT id, name, department, salary FROM employees WHERE department = ?`

	rows3, err := db.Queryx(query3, "技术部")
	if err != nil {
		log.Printf("Queryx 失败: %v\n", err)
		return
	}
	defer rows3.Close()

	for rows3.Next() {
		var emp Employees
		// 方法3.1: 使用 StructScan (推荐)
		if err := rows3.StructScan(&emp); err != nil {
			log.Printf("StructScan 失败: %v\n", err)
			continue
		}
		employees3 = append(employees3, emp)

		// 方法3.2: 也可以使用 MapScan
		// result := make(map[string]interface{})
		// rows3.MapScan(result)
	}

	fmt.Printf("技术部员工(使用Queryx): %d 名\n", len(employees3))

	// 方法4: 使用 Preparex 预编译
	fmt.Println("\n方法4: 使用 Preparex 预编译语句")
	stmt, err := db.Preparex(`SELECT * FROM employees WHERE department = ?`)
	if err != nil {
		log.Printf("Preparex 失败: %v\n", err)
		return
	}
	defer stmt.Close()

	var employees4 []Employees
	err = stmt.Select(&employees4, "技术部")
	if err != nil {
		log.Printf("预编译查询失败: %v\n", err)
	}

	fmt.Printf("技术部员工(使用Preparex): %d 名\n", len(employees4))

	// 方法5: 复杂查询 - 带排序和限制
	fmt.Println("\n方法5: 带排序的查询(按工资降序)")
	var sortedEmployees []Employees
	query5 := `SELECT * FROM employees WHERE department = ? ORDER BY salary DESC`
	db.Select(&sortedEmployees, query5, "技术部")

	fmt.Println("技术部员工(按工资降序排列):")
	for i, emp := range sortedEmployees {
		fmt.Printf("  %d. %s - 工资: %d\n", i+1, emp.Name, emp.Salary)
	}

	// 方法6: 只查询特定字段
	fmt.Println("\n方法6: 只查询姓名和工资字段")
	type SimpleEmployee struct {
		Name   string `db:"name"`
		Salary int    `db:"salary"`
	}

	var simpleEmps []SimpleEmployee
	query6 := `SELECT name, salary FROM employees WHERE department = ?`
	db.Select(&simpleEmps, query6, "技术部")

	for _, emp := range simpleEmps {
		fmt.Printf("  %s: %d\n", emp.Name, emp.Salary)
	}
}

// ==================== 问题2: 查询工资最高的员工 ====================
func queryHighestSalaryEmployee(db *sqlx.DB) {
	// 方法1: 使用 Get 查询单条记录
	fmt.Println("\n方法1: 使用 Get 查询单条记录")
	var emp1 Employees
	query1 := `SELECT * FROM employees ORDER BY salary DESC LIMIT 1`
	err := db.Get(&emp1, query1)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("没有找到员工记录")
			return
		}
		log.Printf("查询失败: %v\n", err)
		return
	}

	fmt.Printf("工资最高的员工(Get):\n")
	fmt.Printf("  姓名: %s\n", emp1.Name)
	fmt.Printf("  部门: %s\n", emp1.Department)
	fmt.Printf("  工资: %d\n", emp1.Salary)

	// 方法2: 使用子查询获取最高工资的员工
	fmt.Println("\n方法2: 使用子查询(更准确)")
	var emp2 Employees
	query2 := `SELECT * FROM employees WHERE salary = (SELECT MAX(salary) FROM employees)`
	err = db.Get(&emp2, query2)
	if err != nil && err != sql.ErrNoRows {
		log.Printf("子查询失败: %v\n", err)
	} else if err == sql.ErrNoRows {
		fmt.Println("没有找到工资最高的员工")
	} else {
		fmt.Printf("工资最高的员工(子查询): %s, 部门: %s, 工资: %d\n",
			emp2.Name, emp2.Department, emp2.Salary)
	}

	// 方法3: 使用 QueryRowx
	fmt.Println("\n方法3: 使用 QueryRowx")
	var emp3 Employees
	query3 := `SELECT * FROM employees ORDER BY salary DESC LIMIT 1`
	row := db.QueryRowx(query3)

	if err := row.StructScan(&emp3); err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("QueryRowx: 没有找到记录")
		} else {
			log.Printf("QueryRowx 扫描失败: %v\n", err)
		}
	} else {
		fmt.Printf("工资最高的员工(QueryRowx): %s, 工资: %d\n", emp3.Name, emp3.Salary)
	}

	// 方法4: 使用 NamedQuery 获取单条
	fmt.Println("\n方法4: 使用 NamedExec + QueryRow")
	// 先获取最高工资值
	var maxSalary int
	db.Get(&maxSalary, "SELECT MAX(salary) FROM employees")

	query4 := `SELECT * FROM employees WHERE salary = :salary`
	row4, err := db.NamedQuery(query4, map[string]interface{}{
		"salary": maxSalary,
	})
	if err != nil {
		log.Printf("NamedQuery 失败: %v\n", err)
		return
	}
	defer row4.Close()

	if row4.Next() {
		var emp4 Employees
		row4.StructScan(&emp4)
		fmt.Printf("工资最高的员工(NamedQuery): %s, 工资: %d\n", emp4.Name, emp4.Salary)
	}

	// 方法5: 处理并列第一的情况
	fmt.Println("\n方法5: 处理工资并列最高的员工")
	var topEmployees []Employees
	query5 := `
        SELECT e.* 
        FROM employees e
        INNER JOIN (
            SELECT MAX(salary) as max_salary 
            FROM employees
        ) m ON e.salary = m.max_salary`

	db.Select(&topEmployees, query5)

	if len(topEmployees) == 0 {
		fmt.Println("没有员工数据")
	} else if len(topEmployees) == 1 {
		fmt.Printf("工资最高的员工: %s (工资: %d)\n",
			topEmployees[0].Name, topEmployees[0].Salary)
	} else {
		fmt.Printf("有 %d 名员工并列最高工资 %d:\n",
			len(topEmployees), topEmployees[0].Salary)
		for i, emp := range topEmployees {
			fmt.Printf("  %d. %s (部门: %s)\n", i+1, emp.Name, emp.Department)
		}
	}
}

// ==================== 更多 sqlx 使用示例 ====================
func moreExamples(db *sqlx.DB) {
	// 示例1: 事务处理
	fmt.Println("\n示例1: 事务处理 - 给技术部员工涨工资")
	tx, err := db.Beginx()
	if err != nil {
		log.Printf("开始事务失败: %v\n", err)
		return
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	// 给所有技术部员工涨薪10%
	result, err := tx.Exec(`
        UPDATE employees 
        SET salary = salary * 1.1 
        WHERE department = ?`, "技术部")
	if err != nil {
		tx.Rollback()
		log.Printf("更新失败: %v\n", err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	fmt.Printf("  给技术部 %d 名员工涨薪10%\n", rowsAffected)

	// 查询更新后的技术部平均工资
	var avgSalary float64
	tx.Get(&avgSalary, `
        SELECT AVG(salary) 
        FROM employees 
        WHERE department = ?`, "技术部")

	fmt.Printf("  技术部平均工资更新后: %.2f\n", avgSalary)

	if err := tx.Commit(); err != nil {
		log.Printf("提交事务失败: %v\n", err)
		return
	}
	fmt.Println("  事务提交成功")

	// 示例2: IN 查询
	fmt.Println("\n示例2: IN 查询 - 多个部门的员工")
	var deptEmployees []Employees
	query, args, err := sqlx.In(`
        SELECT * FROM employees 
        WHERE department IN (?) 
        ORDER BY salary DESC`, []string{"技术部", "市场部"})
	if err != nil {
		log.Printf("构建IN查询失败: %v\n", err)
		return
	}

	query = db.Rebind(query) // 重新绑定参数占位符
	db.Select(&deptEmployees, query, args...)

	fmt.Printf("技术部和市场部的员工(共 %d 名):\n", len(deptEmployees))
	for _, emp := range deptEmployees {
		fmt.Printf("  %s - %s (工资: %d)\n", emp.Name, emp.Department, emp.Salary)
	}

	// 示例3: 统计信息
	fmt.Println("\n示例3: 统计信息")
	type DeptStats struct {
		Department string  `db:"department"`
		Count      int     `db:"count"`
		AvgSalary  float64 `db:"avg_salary"`
		MaxSalary  int     `db:"max_salary"`
		MinSalary  int     `db:"min_salary"`
	}

	var stats []DeptStats
	db.Select(&stats, `
        SELECT 
            department,
            COUNT(*) as count,
            AVG(salary) as avg_salary,
            MAX(salary) as max_salary,
            MIN(salary) as min_salary
        FROM employees
        GROUP BY department
        ORDER BY avg_salary DESC`)

	fmt.Println("各部门统计信息:")
	fmt.Println("  部门      | 人数 | 平均工资 | 最高工资 | 最低工资")
	fmt.Println("  ----------|------|----------|----------|----------")
	for _, stat := range stats {
		fmt.Printf("  %-8s | %4d | %8.0f | %8d | %8d\n",
			stat.Department, stat.Count, stat.AvgSalary,
			stat.MaxSalary, stat.MinSalary)
	}

	// 示例4: 分页查询
	fmt.Println("\n示例4: 分页查询")
	page, pageSize := 1, 3
	var pagedEmployees []Employees
	db.Select(&pagedEmployees, `
        SELECT * FROM employees 
        ORDER BY id 
        LIMIT ? OFFSET ?`, pageSize, (page-1)*pageSize)

	fmt.Printf("第 %d 页，每页 %d 条:\n", page, pageSize)
	for _, emp := range pagedEmployees {
		fmt.Printf("  %s - %s\n", emp.Name, emp.Department)
	}

	// 获取总数
	var total int
	db.Get(&total, "SELECT COUNT(*) FROM employees")
	totalPages := (total + pageSize - 1) / pageSize
	fmt.Printf("  共 %d 条记录，%d 页\n", total, totalPages)

	// 示例5: 使用结构体标签映射
	fmt.Println("\n示例5: 自定义结构体映射")
	type EmployeeAlias struct {
		EmployeeID   int    `db:"id" json:"employee_id"`
		EmployeeName string `db:"name" json:"employee_name"`
		Dept         string `db:"department" json:"dept"`
		Income       int    `db:"salary" json:"income"`
	}

	var aliases []EmployeeAlias
	db.Select(&aliases, "SELECT * FROM employees WHERE department = ?", "技术部")

	fmt.Println("使用自定义字段名映射:")
	for _, a := range aliases {
		fmt.Printf("  ID: %d, 姓名: %s, 部门: %s, 收入: %d\n",
			a.EmployeeID, a.EmployeeName, a.Dept, a.Income)
	}

	// 示例6: 错误处理最佳实践
	fmt.Println("\n示例6: 错误处理示例")
	var nonExistEmp Employees
	err = db.Get(&nonExistEmp, "SELECT * FROM employees WHERE id = ?", 9999)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("  正确处理: 没有找到ID为9999的员工")
		} else {
			fmt.Printf("  其他错误: %v\n", err)
		}
	}

	// 示例7: 批量插入
	fmt.Println("\n示例7: 批量插入新员工")
	newEmployees := []Employees{
		{Name: "新员工1", Department: "技术部", Salary: 20000},
		{Name: "新员工2", Department: "市场部", Salary: 15000},
		{Name: "新员工3", Department: "人事部", Salary: 12000},
	}

	// 使用事务批量插入
	tx2, _ := db.Beginx()
	stmt, _ := tx2.Preparex(`
        INSERT INTO employees (name, department, salary) 
        VALUES (?, ?, ?)`)

	for _, emp := range newEmployees {
		stmt.MustExec(emp.Name, emp.Department, emp.Salary)
	}

	stmt.Close()
	tx2.Commit()
	fmt.Println("  批量插入完成")
}

// ==================== 辅助函数 ====================
func checkError(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}
