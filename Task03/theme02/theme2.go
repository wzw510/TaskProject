package theme02

import "gorm.io/gorm"

/*
事务语句
假设有两个表： accounts 表（包含字段 id 主键， balance 账户余额）和 transactions 表（包含字段 id 主键， from_account_id 转出账户ID，
	to_account_id 转入账户ID， amount 转账金额）。
要求 ：
编写一个事务，实现从账户 A 向账户 B 转账 100 元的操作。在事务中，需要先检查账户 A 的余额是否足够，如果足够则从账户 A 扣除 100 元，向账户 B 增加 100 元，
	并在 transactions 表中记录该笔转账信息。如果余额不足，则回滚事务。
*/

type Accounts struct {
	gorm.Model
	Balance int64
}

type Transactions struct {
	gorm.Model
	From_account_id int64
	To_account_id   int64
}

func Run(db *gorm.DB) {
	/*	db.AutoMigrate(&Accounts{})
		db.AutoMigrate(&Transactions{})

		accounts := []*Accounts{
			{Balance: 100},
			{Balance: 0},
		}
		db.Create(&accounts)*/

	tx := db.Begin()
	account := &Accounts{}
	tx.Where("id = ?", 1).Find(&account)
	tx.Model(&Accounts{}).Where("id = ?", 2).Update("Balance", 100)
	if account.Balance >= 100 {
		account.Balance = account.Balance - 100
		tx.Save(&account)
		transactions := Transactions{From_account_id: 1, To_account_id: 2}
		db.Create(&transactions)
		tx.Commit()
	} else {
		tx.Rollback()
	}
}
