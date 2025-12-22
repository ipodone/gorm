package lesson04

import (
	"fmt"

	"gorm.io/gorm"
)

type Parent struct {
	ID   int `gorm:"primary_key"`
	Name string
}

type Child struct {
	Parent // 这个不是关联，是嵌入
	Age    int
}

func (p *Parent) BeforeCreate(tx *gorm.DB) (err error) {
	fmt.Println("Parent BeforeCreate")
	return nil
}

func (c *Child) BeforeCreate(tx *gorm.DB) (err error) {
	fmt.Println("Child BeforeCreate")
	return nil
}

func RunHook(db *gorm.DB) {
	db.AutoMigrate(&Parent{}, &Child{})

	// 嵌入形式下：子结构体的钩子会覆盖父结构体的钩子
	db.Create(&Child{Parent: Parent{Name: "aa"}, Age: 10})
}
