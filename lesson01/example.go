package lesson01

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           // Standard field for the primary key
	Name         string         // A regular string field
	Email        *string        // A pointer to a string, allowing for null values
	Age          uint8          // An unsigned 8-bit integer
	Birthday     *time.Time     // A pointer to time.Time, can be null
	MemberNumber sql.NullString // Uses sql.NullString to handle nullable strings 成员编号
	ActivatedAt  sql.NullTime   // Uses sql.NullTime for nullable time fields 激活时间
	CreatedAt    time.Time      // Automatically managed by GORM for creation time
	UpdatedAt    time.Time      // Automatically managed by GORM for update time
	ignored      string         // fields that aren't exported are ignored
}

type Member struct { // 使用gorm.Model时，会给DeletedAt字段自动创建索引
	gorm.Model
	Name string
	Age  uint8
}

type Author struct {
	Name  string // `gorm:"type:varchar"` go的type中没有varchar
	Email string
}

type Blog struct {
	Author
	ID      int
	Upvotes int32
}

type Blog2 struct { // 结构体名：User/UserInfo/Blog2 -> 数据库表名：users/user_infos/blog2（即原结构体名有数字的不再加s）
	ID     int64
	Author Author `gorm:"embedded;embeddedPrefix:author_"` // 嵌入（embedded）
	// Author  Author // 关联（Association）
	Upvotes int32 `gorm:"column:votes"` // 点赞数
}

// 关联（Association）：需要明确关联类型：
// 情况1：BelongsTo（Blog 属于 Author）- 即Author为主表、Blog为子表 - 有主表ID的的为子表
// type Blog2 struct {
// 	ID       uint
// 	Title    string
// 	AuthorID uint   // 必须要有外键字段
// 	Author   Author // BelongsTo 关联
// }
// 情况2：HasOne（Blog 拥有一个 Author）- Author 属于 Blog - 即Blog为主表、Author为子表 - 有子表对象的为主表
// type Blog2 struct {
// 	ID     uint
// 	Title  string
// 	Author Author `gorm:"foreignKey:BlogID"` // 需要指定外键
// }

func Run(db *gorm.DB) {
	// db.AutoMigrate(&User{}) // 自动迁移 // 创建表：如果已创建，不再重复创建
	// db.AutoMigrate(&Member{})
	// db.AutoMigrate(&Blog{})
	// db.AutoMigrate(&Blog2{})

	// user := &User{}
	// user.MemberNumber.Valid = true
	// db.Create(user)

	// // create传指针
	// mem := Member{}
	// db.Create(&mem)
	// fmt.Println(mem.ID) // 创建或插入数据后，能返回ID
	// db.Delete(&Member{}, 2)
}
