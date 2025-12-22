package lesson04

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type strArr []string

type UserD struct {
	ID     int
	Skills strArr // 这里嵌入自定义数据类型（定义时，需要创建value存时用方法、scan取时用方法）、之前是嵌入的是结构体
}

func (arr strArr) Value() (driver.Value, error) { // 存
	return strings.Join(arr, ","), nil
}

func (arr *strArr) Scan(value interface{}) error { // 取
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New(fmt.Sprint("Failed to unmarshal JSONB value:", value))
	}

	*arr = strings.Split(string(bytes), ",")
	return nil
}

func RunDefinition(db *gorm.DB) {
	db.AutoMigrate(&UserD{})
	db.Create(&UserD{Skills: strArr{"s1", "s2", "s3"}})

	var user UserD
	db.First(&user, "id = 1")
	fmt.Println(user)

	// sql.NullString{}
	// sql.NullTime{}

	// Scopes 代码：灵活简洁优雅
	// db.Scopes(AmountGreaterThan1000, PaidWithCreditCard).Find(&orders) // 函数：复用
	// db.Scopes(Paginate(r)).Find(&users) // 分页：复用
	// DB.Scopes(TableOfYear(user, 2019)).Find(&users);DB.Scopes(TableOfOrg(user, "org1")).Find(&users) // 指定表/库（分表/分库）：复用
	// 动态条件（闭包）：复用
}
