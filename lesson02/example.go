package lesson02

import (
	"time"

	"gorm.io/gorm"
)

// GORM 中钩子（Hooks）的执行顺序 - insert
// 1. BeforeSave - 触发时机：任何保存操作之前（Create 和 Update 都会触发）
// 通用保存前的逻辑，如数据校验、加密
// 2. BeforeCreate - 触发时机：仅 Create 操作之前
// 创建特有的逻辑
// 3. 关联前的 save（BelongsTo）- 场景：保存属于关联（外键在当前表）
// type User struct {
//     gorm.Model
//     CompanyID uint
//     Company   Company  // BelongsTo 关联
// }
// 在保存 User 前，会先检查 Company 是否存在
// 如果 Company 是新对象，会先保存 Company
// 4. 插入记录至数据库 - 场景：实际执行 INSERT 语句到数据库表
// 5. 关联后的 save（HasOne/HasMany/Many2Many）- 场景：保存包含关联（外键在关联表）
// type User struct {
//     gorm.Model
//     CreditCard CreditCard // HasOne 关联
//     Orders     []Order    // HasMany 关联
//     Languages  []Language `gorm:"many2many:user_languages;"` // Many2Many
// }
// User 保存后，才会保存 CreditCard、Orders 等
// 因为需要先知道 User 的 ID
// 6. AfterCreate - 触发时机：记录插入后，仅 Create 操作
// 创建后的逻辑，如发送欢迎邮件
// 7. AfterSave - 触发时机：任何保存操作之后（Create 和 Update 都会触发）
// 通用保存后的逻辑，如更新缓存
// 8. 事务提交/回滚 - 场景：所有钩子和关联操作完成后的最终步骤
//
// GORM 中钩子（Hooks）的执行顺序 - insert
// 1. BeforeSave
// 2. BeforeUpdate
// 3. 关联前的 save（BelongsTo）
// 4. 更新记录至数据库
// 5. 关联后的 save（HasOne/HasMany/Many2Many）
// 6. AfterUpdate
// 7. AfterSave
// 8. 事务提交/回滚
//
// GORM 中钩子（Hooks）的执行顺序 - delete
// 1. BeforeDelete
// 2. 删除 db 中的数据
// 3. AfterDelete
// 4. 事务提交/回滚
//
// 理解这个执行顺序对于处理复杂的数据校验、关联保存和业务逻辑至关重要，特别是在需要保证数据一致性的场景下。

// hoot 钩子
// Omit 省略
// clause 条款 条件
// upsert 更新插入
// Plain SQL 原生SQL
// DryRun 试运行

// 1、创建（insert）：Create
// 2、查询（select）：First、Find
// 3、更新（update）：Update、Updates、UpdateColumn
// （1）阻止全局更新:
// 如果你执行一个没有任何条件的批量更新，GORM 默认不会运行，并且会返回 ErrMissingWhereClause 错误
// 你可以用一些条件，使用原生 SQL 或者启用 AllowGlobalUpdate 模式
// 4、删除（delete）：Delete
// （1）阻止全局删除
// 当你试图执行不带任何条件的批量删除时，GORM将不会运行并返回ErrMissingWhereClause 错误
// 如果一定要这么做，你必须添加一些条件，或者使用原生SQL，或者开启AllowGlobalUpdate 模式
// （2）软删除
// 如果你的模型包含了 gorm.DeletedAt字段（该字段也被包含在gorm.Model中），那么该模型将会自动获得软删除的能力！
// 当调用Delete时，GORM并不会从数据库中删除该记录，而是将该记录的DeleteAt设置为当前时间，而后的一般查询方法将无法查找到此条记录。
// gorm.DeletedAt字段：有这个字段时，一般查询时，会加上`users`.`deleted_at` IS NULL条件
// 查找被软删除的记录 - 你可以使用Unscoped来查询到被软删除的记录
// 永久删除 - 你可以使用 Unscoped来永久删除匹配的记录
//
// 5、SQL构造器 - 原生SQL：db.Exec("UPDATE users SET name = ?", "jinzhu")
// （1）db.Raw()：用于 查询（返回数据）- SELECT（查询用 Raw+Scan）
// 特点：返回 *gorm.DB，可以链式调用 Scan()、Find() 等方法；支持参数绑定防止 SQL 注入；需要手动映射结果到结构体
// （2）db.Exec()：用于 执行（不返回数据）- NSERT/UPDATE/DELETE/CREATE/ALTER/DROP（操作用 Exec）
// 特点：返回 gorm.DB（含 Error 和 RowsAffected）；不返回数据，只返回影响行数；用于 DML（数据操作）和 DDL（数据定义）
// 另：需要错误处理
// result := db.Exec("INSERT INTO users (name) VALUES (?)", "Alice")
// if result.Error != nil {
//     log.Fatal("插入失败:", result.Error)
// }
//
// 6、保存（save）：Save - 保存 是一个组合函数。 如果保存值不包含主键，它将执行 Create，否则它将执行 Update (包含所有字段)。
// debug、dryrun：打印sql

// db.Model(&User{})、db.Model(&user)简单说明区别
// 1. db.Model(&User{}) - 面向模型类
// 用途：不指定具体记录，对整张表或满足条件的多条记录进行操作；用于 批量操作 或 查询条件构建
// 2. db.Model(&user) - 面向模型实例
// 指定具体记录，对该记录的字段进行操作；用于 单个记录 的 CRUD 操作；自动识别记录的 主键值
// ！！！记住简单的规则：
// &User{} → 我要操作 表（多条记录）
// &user → 我要操作 这条记录（单条记录）

// SQL 注入风险（字符串拼接 -> 参数化查询）
// 一句话定义：SQL 注入就是攻击者通过输入恶意数据，"注入" 并执行非预期的 SQL 命令，从而操纵数据库。
// ！！！核心原理：把用户输入直接拼接到 SQL 语句中，导致输入内容被当作 SQL 代码执行。
// 攻击示例：登录绕过、数据泄露、删除数据
// 防御方法：参数化查询（最有效 - 安全：使用参数绑定 - 原理：数据库将参数和数据分开处理，参数不会被解释为 SQL 代码。）、使用 GORM 方法（安全：GORM 自动参数化）、白名单验证（安全：限制输入值）、最小权限原则（数据库用户只给必要权限、不给 DROP、DELETE、ALTER 等危险权限）
// ? 占位符
// ！！！记住黄金法则：永远不要把用户输入直接拼接到 SQL 语句中！ 使用参数化查询是防止 SQL 注入的最有效方法。
//
// ❌ 危险：字符串拼接（SQL 注入！）
// name := getUserInput() // 假如输入: "Alice'; DROP TABLE users;--"
// db.Exec("UPDATE users SET name = '" + name + "' WHERE id = 1")
// ✅ 安全：使用参数绑定
// db.Exec("UPDATE users SET name = ? WHERE id = ?", name, 1)
//
// ❌ 危险：字符串拼接（有注入风险）
// func unsafeQuery(userInput string) {
//     query := "SELECT * FROM users WHERE name = '" + userInput + "'"
//     db.Raw(query).Scan(&users)
//     // 输入: admin' OR '1'='1  → 注入成功
// }
// ✅ 安全：参数化查询（无注入风险）
// func safeQuery(userInput string) {
//     db.Raw("SELECT * FROM users WHERE name = ?", userInput).Scan(&users)
//     // 输入: admin' OR '1'='1  → 被当作普通字符串查询
// }

// 什么时候该用 GORM 方法 vs Raw/Exec？
// 需求	               推荐方法	                    原因
// 简单 CRUD	       GORM 方法 (Create, Update)	更简洁，自动处理
// 复杂查询	           db.Raw()	                    灵活，支持原生 SQL
// 批量操作	           db.Exec()	        		性能更好
// 存储过程	           db.Exec() 或 db.Raw()		需要原生 SQL
// 数据库维护	       db.Exec()					DDL 操作
// 动态 SQL	           db.Raw()						字符串构建复杂 SQL
//
// ！！！记住简单的口诀：
// 简单操作 → 用 GORM 方法
// 复杂操作 → 用原生 SQL
// 要数据 → Raw() + Scan()
// 改数据 → Exec()

type User struct { // 结构体、方法、字段：首字母都大写 或 查询go开发规范
	gorm.Model
	Name     string
	Age      int
	Birthday time.Time
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) { // 给User挂/创建一个钩子函数
	u.Name = u.Name + "_12123"
	return
}

type CreditCard struct { // 子表：有主表ID的的为子表
	gorm.Model
	Number     string
	BankUserID uint // // CreditCard 属于 BankUser
}

type BankUser struct { // 主表：有子表对象的为主表
	gorm.Model
	Name       string
	CreditCard CreditCard // BankUser 拥有一个 CreditCard
}

func Run(db *gorm.DB) {
	// db.AutoMigrate(&User{})
	// db.AutoMigrate(&BankUser{})
	// db.AutoMigrate(&CreditCard{})

	// user := User{Name: "Jinzhu", Age: 18, Birthday: time.Now()}

	// fmt.Println(user.ID, user)
	// result := db.Create(&user) // 通过数据的指针来创建（为何传指针：因为这里需要把ID回写进去，需要改User的ID值；它不仅会把ID返回来，还会把对应的值全部返回到结构体中）
	// fmt.Println(user.ID, user)
	// fmt.Println(result.Error)
	// fmt.Println(result.RowsAffected)
	// user.ID             // 返回插入数据的主键
	// result.Error        // 返回 error
	// result.RowsAffected // 返回插入记录的条数

	// users := []*User{
	// 	{Name: "Jinzhu", Age: 18, Birthday: time.Now()},
	// 	{Name: "Jackson", Age: 19, Birthday: time.Now()},
	// }

	// db.Create(users)
	// fmt.Println(users[0])

	// db.Create(&BankUser{
	// 	Name:       "jinzhu",
	// 	CreditCard: CreditCard{Number: "411111111111"},
	// })

	// 当ID冲突时，什么不做
	// user := User{Name: "Jinzhu", Age: 18, Birthday: time.Now()}
	// user.ID = 7
	// db.Debug().Clauses(clause.OnConflict{DoNothing: true}).Create(&user)
	// 当ID、name都冲突时，更新updated_at字段
	// user := User{Name: "Jinzhu", Age: 19, Birthday: time.Now()}
	// user.ID = 1
	// db.Debug().Clauses(clause.OnConflict{
	// 	Columns:   []clause.Column{{Name: "name"}}, // 这里的name冲突无意义，因为这里ID一定冲突
	// 	DoUpdates: clause.AssignmentColumns([]string{"updated_at"}),
	// }).Create(&user)

	// var user User
	// fmt.Println(user)
	// db.Debug().First(&user) // 查询时会把查出来的数据，返回到对应的结构体中（这里是结构体的实例：可以叫对象）
	// // fmt.Println(user)
	// err := db.Debug().Take(&user).Error
	// if err != nil {
	// 	panic(err)
	// }

	// user.ID = 1
	// db.Debug().First(&user, []int{1, 2, 3})

	// var users []User
	// db.Debug().Find(&users)

	// var user User
	// user.ID = 1
	// err := db.Debug().First(&user, "name = ?", "123123")
	// if err != nil {
	// 	panic(err)
	// }

	// var result []Result
	// db.Debug().Table("users").Select("name", "age").Where("name = ?", "Jinzhu_12123").Scan(&result)
	// fmt.Println(result)
	// 说明：1、select最常用 2、字段返回少的情况下，可以用scan返回到新建的结构体对象中
}

type Result struct {
	Name string
	Age  int
}
