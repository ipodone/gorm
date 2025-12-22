package lesson03_02

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name        string
	CreditCards []CreditCard
}

// 属于：多个人，属于一个公司
// 拥有：一个人，拥有多卡
// type User struct {
// 	gorm.Model
// 	Name       string     `gorm:"unique;index;size:50"`
// 	CreditCard CreditCard `gorm:"foreignKey:Number;references:Name"`
// }

type CreditCard struct {
	gorm.Model
	Number string
	UserID uint
}

func Run(db *gorm.DB) {
	// db.AutoMigrate(&User{})
	// db.AutoMigrate(&CreditCard{})

	// user := User{Name: "zhou"}
	// db.Create(&user)

	// card := CreditCard{Number: "zhou", UserID: 1}
	// db.Create(&card)

	// card2 := CreditCard{Number: "2222", UserID: 1}
	// db.Create(&card2)

	// user := User{}
	// db.Debug().Preload("CreditCards").First(&user, 1)
	// fmt.Println(user)
}
