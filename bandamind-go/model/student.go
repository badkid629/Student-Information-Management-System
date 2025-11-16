package model

import "gorm.io/gorm"

type Student struct {
	gorm.Model
	StudentID string `json:"studentId" form:"studentId"`
	Name      string `json:"name" form:"name"`
	Sex       string `json:"sex" form:"sex"`
	Class     string `json:"class" form:"class"`
}
