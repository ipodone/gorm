package lesson03_04

import (
	"gorm.io/gorm"
)

type Address struct {
	ID       uint `gorm:"primarykey"`
	Address1 string
	UserID   uint
}

type Email struct {
	ID     uint `gorm:"primarykey"`
	Email  string
	UserID uint
}

type Language struct {
	ID   uint `gorm:"primarykey"`
	Name string
}

type Company struct {
	ID   uint `gorm:"primarykey"`
	Name string
}

type User struct {
	ID             uint `gorm:"primarykey"`
	Name           string
	BillingAddress Address // 一对一 // 账单地址
	// ShippingAddress Address // 一对一 // 送货地址 // 这里不能放两个Address（映射会有问题），如果要用需要分别加上个各自唯一标识，如BillingAddressID（加上不成属于了吗，？这里有问题，先用一个）
	Emails    []Email    // 一对多
	Languages []Language `gorm:"many2many:user_languages;"` // 多对多
	CompanyID uint       // 属于
	Company   Company
}

func CreateUser(db *gorm.DB) {
	comp := Company{Name: "Comp"}
	db.Create(&comp)

	user := User{
		Name:           "jinzhu11111",
		BillingAddress: Address{Address1: "Billing Address - Address 11111"},
		// ShippingAddress: Address{Address1: "Shipping Address - Address 111111"},
		Emails: []Email{
			{Email: "11@example.com"},
			{Email: "22@example.com"},
		},
		Languages: []Language{
			{Name: "ZH"},
			{Name: "EN"},
		},
		CompanyID: comp.ID,
		// 需要先创建Company，因为User依赖于Company，即
		// 对于属于关系：首先要创建属于者的表数据，才能创建其他表数据
		// 对于拥有关系：首先要创建拥有者的表数据，才能创建其他表数据
	}
	db.Create(&user)
}

func Run(db *gorm.DB) {
	// db.AutoMigrate(&User{})
	// db.AutoMigrate(&Language{})
	// db.AutoMigrate(&Email{})
	// db.AutoMigrate(&Address{})
	// db.AutoMigrate(&Company{})

	// insert
	// CreateUser(db)

	// select
	// var user User
	// db.First(&user)
	// db.Preload("BillingAddress").Preload("Emails").First(&user)
	// db.Preload(clause.Associations).First(&user)
	// fmt.Println(user)

	// var langs []Language
	// db.Model(&User{ID: 1}).Association("Languages").Find(&langs)
	// fmt.Println(langs)

	// INSERT INTO `companies` (`name`,`id`) VALUES ('Comp',1) ON DUPLICATE KEY UPDATE `name`=VALUES(`name`)
	// ON DUPLICATE KEY：如果存在重复的主键，则更新；否则，insert

	// update
	// var user User
	// db.Preload(clause.Associations).First(&user)
	// user.BillingAddress = Address{Address1: "111"} // 加
	// user.BillingAddress.Address1 = "444" // 改（用这个）
	// db.Debug().Updates(&user) // 仅更新外键
	// db.Debug().Session(&gorm.Session{FullSaveAssociations: true}).Updates(&user) // 更新所有（用这个）
	// fmt.Println(user)

	// 如何清空带有外键的表
	// 	SET FOREIGN_KEY_CHECKS = 0;
	// TRUNCATE TABLE [ChildTable];
	// SET FOREIGN_KEY_CHECKS = 1;
	// 或者把表删了，重建表

	// 如果user中有2个Address，就会发生异常，因为2个地址不能明确的判定出对应关系，这个时候应该在结构中明确指定地址ID

	// 一对多更新
	// var emails []Email
	// db.Model(&User{ID: 1}).Association("Emails").Find(&emails)
	// emails[0].Email = "1111@example.com"
	// db.Debug().Session(&gorm.Session{FullSaveAssociations: true}).Model(&User{ID: 1}).Association("Emails").Replace(emails)
	// db.Debug().Model(&User{ID: 1}).Association("Emails").Replace(&Email{Email: "11@11.com"}, &Email{Email: "22@22.com"}) // 软删除

	// 多对多更新
	// var langZH, langEN Language
	// db.First(&langZH, "name = ?", "ZH")
	// db.First(&langEN, "name = ?", "EN")
	// db.Debug().Model(&User{ID: 1}).Association("Languages").Replace(&langZH) // 必须是引用
	// db.Debug().Model(&User{ID: 1}).Association("Languages").Delete(langZH)
	// db.Debug().Model(&User{ID: 1}).Association("Languages").Append(&langZH) // 必须是引用
	// db.Debug().Model(&User{ID: 1}).Association("Languages").Append(&Language{Name: "FR"})
	// db.Debug().Model(&User{ID: 1}).Association("Languages").Clear()

	// 删除关联
	// db.Debug().Select("Emails", "Languages", "BillingAddress").Delete(&User{ID: 1})

	// 是的，GORM 确实比原生 SQL 有性能开销
	// Select(clause.Associations) - 查询时预加载数据、Association("Languages") - 操作关联关系
	// 建议：
	// 查询展示用 Preload 或 Select(clause.Associations)
	// 增删改关联用 Association()
	// 对于性能敏感的场景，考虑使用原生 SQL 或明确指定预加载的字段
}
