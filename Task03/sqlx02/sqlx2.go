package sqlx02

import (
	"database/sql"
	"fmt"
	"github.com/jmoiron/sqlx"
	"gorm.io/gorm"
	"log"
	"strings"
	"time"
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

// ==================== 基础查询：价格大于50的书籍 ====================
func queryBooksOver50(db *sqlx.DB) {
	// 方法1: 基础查询 - 使用 Select
	fmt.Println("\n方法1: 基础 Select 查询")
	var books []Book
	query := `SELECT * FROM books WHERE price > ? ORDER BY price DESC`

	err := db.Select(&books, query, 50.0)
	if err != nil {
		log.Printf("查询失败: %v\n", err)
		return
	}

	fmt.Printf("找到 %d 本价格大于50元的书籍:\n", len(books))
	for i, book := range books {
		fmt.Printf("  %d. 《%s》- %s (￥%.2f) ",
			i+1, book.Title, book.Author, book.Price)
	}

	// 方法2: 使用 Get 查询总数
	fmt.Println("\n方法2: 查询统计信息")
	var totalBooks, expensiveBooks int
	var avgPrice, maxPrice float64

	db.Get(&totalBooks, "SELECT COUNT(*) FROM books")
	db.Get(&expensiveBooks, "SELECT COUNT(*) FROM books WHERE price > ?", 50.0)
	db.Get(&avgPrice, "SELECT AVG(price) FROM books WHERE price > ?", 50.0)
	db.Get(&maxPrice, "SELECT MAX(price) FROM books WHERE price > ?", 50.0)

	fmt.Printf("书籍总数: %d\n", totalBooks)
	fmt.Printf("价格>50的书籍: %d\n", expensiveBooks)
	fmt.Printf("高价书籍平均价格: ￥%.2f\n", avgPrice)
	fmt.Printf("最高价格: ￥%.2f\n", maxPrice)

	// 方法3: 分页查询
	fmt.Println("\n方法3: 分页查询价格>50的书籍")
	page, pageSize := 1, 3
	var pagedBooks []Book
	pageQuery := `
        SELECT * FROM books 
        WHERE price > ? 
        ORDER BY price DESC 
        LIMIT ? OFFSET ?`

	db.Select(&pagedBooks, pageQuery, 50.0, pageSize, (page-1)*pageSize)

	fmt.Printf("第%d页 (每页%d条):\n", page, pageSize)
	for i, book := range pagedBooks {
		fmt.Printf("  %d. 《%s》 (￥%.2f)\n", i+1, book.Title, book.Price)
	}
}

// ==================== 高级查询示例 ====================
func advancedQueries(db *sqlx.DB) {
	// 1. 复杂条件查询
	fmt.Println("\n1. 复杂条件查询")
	var complexBooks []Book
	complexQuery := `
        SELECT * FROM books 
        WHERE price > ? 
          AND stock > ? 
          AND (author LIKE ? OR title LIKE ?)
        ORDER BY price DESC, stock DESC`

	err := db.Select(&complexBooks, complexQuery,
		50.0,   // 价格大于50
		20,     // 库存大于20
		"%柴%",  // 作者包含"柴"
		"%Go%", // 书名包含"Go"
	)

	if err != nil {
		log.Printf("复杂查询失败: %v\n", err)
	} else {
		fmt.Printf("找到 %d 本符合条件的书籍:\n", len(complexBooks))
		for _, book := range complexBooks {
			fmt.Printf("  《%s》- %s (￥%.2f)\n",
				book.Title, book.Author, book.Price)
		}
	}

	// 2. 连接查询（如果有多张表）
	fmt.Println("\n2. 聚合查询 - 按作者统计")
	/*var authorStats []AuthorStats
		statsQuery := `
	        SELECT
	            author,
	            COUNT(*) as book_count,
	            AVG(price) as avg_price,
	            MAX(price) as max_price,
	            SUM(stock) as total_stock
	        FROM books
	        WHERE price > ?
	        GROUP BY author
	        HAVING COUNT(*) >= 1
	        ORDER BY avg_price DESC`

		db.Select(&authorStats, statsQuery, 50.0)*/

	fmt.Println("作者统计 (价格>50的书籍):")
	fmt.Println("  作者      | 书籍数量 | 平均价格 | 最高价格 | 总库存")
	fmt.Println("  ----------|----------|----------|----------|----------")
	/*	for _, stat := range authorStats {
				fmt.Printf("  %-8s | %8d | %8.2f | %8.2f | %8d\n",
					stat.Author, stat.BookCount, stat.AvgPrice,
					stat.MaxPrice, stat.TotalStock)
			}

			// 3. 使用结构体扩展
			fmt.Println("\n3. 使用扩展结构体查询")
			var booksWithStats []BookWithStats
			extendedQuery := `
		        SELECT
		            b.*,
		            (SELECT AVG(price) FROM books WHERE author = b.author) as avg_price,
		            (SELECT SUM(stock) FROM books WHERE author = b.author) as total_stock,
		            (SELECT COUNT(*) FROM books WHERE author = b.author) as books_count
		        FROM books b
		        WHERE b.price > ?
		        ORDER BY b.price DESC`

			db.Select(&booksWithStats, extendedQuery, 50.0)

			fmt.Println("书籍详情带作者统计:")
			for _, book := range booksWithStats {
				fmt.Printf("  《%s》- %s\n", book.Title, book.Author)
				fmt.Printf("    价格: ￥%.2f, 该作者平均价格: ￥%.2f\n",
					book.Price, book.AvgPrice)
				fmt.Printf("    该作者共有 %d 本书，总库存: %d\n",
					book.BooksCount, book.TotalStock)
			}*/

	// 4. 动态查询构建
	fmt.Println("\n4. 动态查询构建")
	searchBooks(db, &BookSearchParams{
		MinPrice:  60.0,
		MaxPrice:  100.0,
		Author:    "",
		Keyword:   "Go",
		InStock:   true,
		SortBy:    "price",
		SortOrder: "DESC",
	})

	// 5. 使用 NamedQuery
	fmt.Println("\n5. 使用 NamedQuery 查询")
	namedQueryExample(db)

	// 6. 使用 IN 查询
	fmt.Println("\n6. 使用 IN 查询多个作者")
	inQueryExample(db)

	// 7. 查询单个字段
	fmt.Println("\n7. 查询单个字段到切片")
	singleFieldQuery(db)
}

// BookSearchParams 搜索参数
type BookSearchParams struct {
	MinPrice  float64
	MaxPrice  float64
	Author    string
	Keyword   string
	InStock   bool
	SortBy    string
	SortOrder string
}

// 动态查询构建
func searchBooks(db *sqlx.DB, params *BookSearchParams) {
	var books []Book
	query := "SELECT * FROM books WHERE 1=1"
	args := []interface{}{}

	// 动态添加条件
	if params.MinPrice > 0 {
		query += " AND price >= ?"
		args = append(args, params.MinPrice)
	}
	if params.MaxPrice > 0 {
		query += " AND price <= ?"
		args = append(args, params.MaxPrice)
	}
	if params.Author != "" {
		query += " AND author LIKE ?"
		args = append(args, "%"+params.Author+"%")
	}
	if params.Keyword != "" {
		query += " AND (title LIKE ? OR author LIKE ?)"
		args = append(args, "%"+params.Keyword+"%", "%"+params.Keyword+"%")
	}
	if params.InStock {
		query += " AND stock > 0"
	}

	// 排序
	if params.SortBy != "" {
		validSortFields := map[string]bool{
			"price": true, "title": true, "author": true, "stock": true,
		}
		if validSortFields[params.SortBy] {
			query += " ORDER BY " + params.SortBy
			if strings.ToUpper(params.SortOrder) == "DESC" {
				query += " DESC"
			} else {
				query += " ASC"
			}
		}
	}

	fmt.Printf("动态查询SQL: %s\n", query)
	fmt.Printf("查询参数: %v\n", args)

	err := db.Select(&books, query, args...)
	if err != nil {
		log.Printf("动态查询失败: %v\n", err)
		return
	}

	fmt.Printf("找到 %d 本符合条件的书籍:\n", len(books))
	for _, book := range books {
		fmt.Printf("  《%s》- %s (￥%.2f)\n",
			book.Title, book.Author, book.Price)
	}
}

// NamedQuery 示例
func namedQueryExample(db *sqlx.DB) {
	var books []Book
	query := `
        SELECT * FROM books 
        WHERE price > :min_price 
          AND stock > :min_stock
          AND (author LIKE :keyword OR title LIKE :keyword)
        ORDER BY :sort_field :sort_order
        LIMIT :limit`

	params := map[string]interface{}{
		"min_price":  50.0,
		"min_stock":  10,
		"keyword":    "%Go%",
		"sort_field": "price",
		"sort_order": "DESC",
		"limit":      5,
	}

	// NamedQuery 不支持直接绑定排序字段，需要特殊处理
	// 这里我们使用 Queryx + NamedStmt
	stmt, err := db.PrepareNamed(query)
	if err != nil {
		log.Printf("PrepareNamed 失败: %v\n", err)
		return
	}
	defer stmt.Close()

	rows, err := stmt.Queryx(params)
	if err != nil {
		log.Printf("NamedQuery 失败: %v\n", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var book Book
		if err := rows.StructScan(&book); err != nil {
			log.Printf("StructScan 失败: %v\n", err)
			continue
		}
		books = append(books, book)
	}

	fmt.Printf("NamedQuery 找到 %d 本书:\n", len(books))
	for _, book := range books {
		fmt.Printf("  《%s》 (￥%.2f)\n", book.Title, book.Price)
	}
}

// IN 查询示例
func inQueryExample(db *sqlx.DB) {
	authors := []string{"柴树杉", "许式伟", "谢孟军"}

	// 构建 IN 查询
	query, args, err := sqlx.In(
		`SELECT * FROM books 
         WHERE author IN (?) 
           AND price > ?
         ORDER BY price DESC`,
		authors, 50.0)

	if err != nil {
		log.Printf("构建IN查询失败: %v\n", err)
		return
	}

	query = db.Rebind(query)
	var books []Book
	err = db.Select(&books, query, args...)

	if err != nil {
		log.Printf("IN查询失败: %v\n", err)
		return
	}

	fmt.Printf("找到 %d 本指定作者的书籍:\n", len(books))
	for _, book := range books {
		fmt.Printf("  《%s》- %s (￥%.2f)\n",
			book.Title, book.Author, book.Price)
	}
}

// 查询单个字段
func singleFieldQuery(db *sqlx.DB) {
	var titles []string
	var prices []float64

	// 查询所有书名
	db.Select(&titles, "SELECT title FROM books WHERE price > ?", 50.0)
	fmt.Printf("价格>50的书名: %v\n", titles)

	// 查询所有价格
	db.Select(&prices, "SELECT price FROM books WHERE price > ? ORDER BY price", 50.0)
	fmt.Printf("价格>50的价格列表: %v\n", prices)

	// 查询书名和价格的映射
	type BookPrice struct {
		Title string  `db:"title"`
		Price float64 `db:"price"`
	}
	var bookPrices []BookPrice
	db.Select(&bookPrices, "SELECT title, price FROM books WHERE price > ?", 50.0)
	fmt.Println("书名和价格映射:")
	for _, bp := range bookPrices {
		fmt.Printf("  《%s》: ￥%.2f\n", bp.Title, bp.Price)
	}
}

// ==================== 事务操作示例 ====================
func transactionExample(db *sqlx.DB) {
	fmt.Println("\n事务示例: 更新书籍价格并记录日志")

	tx, err := db.Beginx()
	if err != nil {
		log.Printf("开始事务失败: %v\n", err)
		return
	}

	// 使用 defer 确保事务回滚
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	// 1. 更新价格大于100的书籍，打8折
	updateResult, err := tx.Exec(`
        UPDATE books 
        SET price = price * 0.8 
        WHERE price > ?`, 100.0)

	if err != nil {
		tx.Rollback()
		log.Printf("更新价格失败: %v\n", err)
		return
	}

	rowsAffected, _ := updateResult.RowsAffected()
	fmt.Printf("  更新了 %d 本高价书籍的价格(8折)\n", rowsAffected)

	// 2. 查询更新后的数据
	var updatedBooks []Book
	err = tx.Select(&updatedBooks, `
        SELECT * FROM books 
        WHERE price > ? 
        ORDER BY price DESC`, 80.0)

	if err != nil {
		tx.Rollback()
		log.Printf("查询失败: %v\n", err)
		return
	}

	fmt.Printf("  更新后价格>80的书籍: %d 本\n", len(updatedBooks))

	// 3. 插入操作日志（假设有日志表）
	_, err = tx.Exec(`
        INSERT INTO operation_logs (operation, details, created_at) 
        VALUES (?, ?, ?)`,
		"UPDATE_BOOK_PRICE",
		fmt.Sprintf("更新了 %d 本书籍价格", rowsAffected),
		time.Now())

	// 如果日志表不存在，忽略这个错误
	if err != nil {
		fmt.Printf("  警告: 记录日志失败: %v\n", err)
		// 可以根据需要决定是否回滚
		// tx.Rollback()
		// return
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		log.Printf("提交事务失败: %v\n", err)
		return
	}

	fmt.Println("  事务提交成功")

	// 验证结果
	fmt.Println("\n验证更新结果:")
	var finalBooks []Book
	db.Select(&finalBooks, `
        SELECT * FROM books 
        WHERE price > 80 
        ORDER BY price DESC`)
	/*
		for _, book := range finalBooks {
			// 应用业务逻辑
			book.ApplyDiscount(0.9) // 额外9折
			book.SetExpensiveFlag(70.0)

			fmt.Printf("  《%s》- 原价: ￥%.2f, 折后: ￥%.2f",
				book.Title, book.Price, book.DiscountPrice)
			if book.IsExpensive {
				fmt.Printf(" (昂贵)")
			}
			fmt.Println()
		}*/
}

// ==================== 错误处理示例 ====================
func errorHandlingExample(db *sqlx.DB) {
	fmt.Println("\n错误处理示例:")

	// 1. 查询不存在的记录
	fmt.Println("1. 查询不存在的记录:")
	var nonExistBook Book
	err := db.Get(&nonExistBook, "SELECT * FROM books WHERE id = ?", 9999)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("  正确处理: 没有找到ID为9999的书籍")
		} else {
			fmt.Printf("  其他错误: %v\n", err)
		}
	}

	// 2. 处理 NULL 值
	fmt.Println("\n2. 处理 NULL 值:")
	var booksWithNull []Book
	db.Select(&booksWithNull, "SELECT * FROM books ORDER BY id")

	for _, book := range booksWithNull {
		fmt.Printf("  《%s》", book.Title)

		/*		if book.Published.Valid {
					fmt.Printf(" - 出版于: %d年", book.GetPublishedYear())
				} else {
					fmt.Printf(" - 出版时间未知")
				}

				if book.ISBN.Valid {
					fmt.Printf(" (ISBN: %s)", book.ISBN.String)
				}
				fmt.Println()*/
	}

	// 3. 验证数据
	fmt.Println("\n3. 数据验证:")
	var allBooks []Book
	db.Select(&allBooks, "SELECT * FROM books")

	validCount, invalidCount := 0, 0
	/*	for _, book := range allBooks {
		if err := book.Validate(); err != nil {
			fmt.Printf("  无效书籍: 《%s》- %v\n", book.Title, err)
			invalidCount++
		} else {
			validCount++
		}
	}*/

	fmt.Printf("  有效书籍: %d, 无效书籍: %d\n", validCount, invalidCount)

	// 4. 使用 Must 系列方法（panic on error）
	fmt.Println("\n4. 使用 Must 方法（出错时panic）:")

	// MustExec - 如果出错会panic
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  捕获到panic: %v\n", r)
		}
	}()

	// 尝试插入重复数据（如果title有唯一约束会失败）
	// result := db.MustExec(`
	//     INSERT INTO books (title, author, price)
	//     VALUES (?, ?, ?)`,
	//     "Go语言编程", "许式伟", 89.50)
	// fmt.Printf("  MustExec 插入成功，影响行数: %d\n", result.RowsAffected())
}

// ==================== 辅助函数 ====================
// QueryBooks 封装查询函数
func QueryBooks(db *sqlx.DB, query string, args ...interface{}) ([]Book, error) {
	var books []Book
	err := db.Select(&books, query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询书籍失败: %w", err)
	}
	return books, nil
}

// GetBookByID 根据ID获取书籍
func GetBookByID(db *sqlx.DB, id int) (*Book, error) {
	var book Book
	err := db.Get(&book, "SELECT * FROM books WHERE id = ?", id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("书籍不存在 (ID: %d)", id)
		}
		return nil, fmt.Errorf("查询失败: %w", err)
	}
	return &book, nil
}

// UpdateBookPrice 更新书籍价格
func UpdateBookPrice(db *sqlx.DB, id int, newPrice float64) error {
	result, err := db.Exec("UPDATE books SET price = ? WHERE id = ?", newPrice, id)
	if err != nil {
		return fmt.Errorf("更新失败: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("书籍不存在 (ID: %d)", id)
	}

	return nil
}
