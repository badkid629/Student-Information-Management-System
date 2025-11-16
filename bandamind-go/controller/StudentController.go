package controller

import (
	"bandamind/common"
	"bandamind/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

type deleteStudentRequest struct {
	StudentId string `json:"studentId"` // 对应前端的studentId
}

func StudentRegister(c *gin.Context) {
	DB := common.GetDB()
	// 获取参数
	studentId := c.PostForm("studentId")
	name := c.PostForm("name")
	sex := c.PostForm("sex")
	class := c.PostForm("class")
	// 数据验证
	if len(studentId) != 4 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"code": 422, "msg": "学号必须为4位"})
		return
	}
	if sex == "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"code": 422, "msg": "请输入性别"})
		return
	}
	if class == "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"code": 422, "msg": "请输入班级"})
		return
	}

	// 名字
	if len(name) == 0 {
		name = "aaa"
	}
	if isStudentIDExist(DB, studentId) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"code": 422, "msg": "学生已存在"})
		return
	}
	newStudent := model.Student{
		StudentID: studentId,
		Name:      name,
		Sex:       sex,
		Class:     class,
	}
	DB.Create(&newStudent)

	// 返回 JSON 响应
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "注册成功"})
}

func StudentSearch(c *gin.Context) {
	DB := common.GetDB()
	//获取参数
	studentId := c.Query("studentId")
	if len(studentId) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请输入学生id",
		})
		return
	}
	student, err := getStudentByStudentID(DB, studentId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "学生不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "查询失败"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "success",
		"data": student,
	})

}
func UpdateStudent(c *gin.Context) {
	DB := common.GetDB()
	// 获取参数
	studentId := c.PostForm("studentId")
	name := c.PostForm("name")
	sex := c.PostForm("sex")
	class := c.PostForm("class")
	// 数据验证
	if studentId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "学号不能为空",
		})
		return
	}

	if name == "" && sex == "" && class == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "至少提供一个更新字段",
		})
		return
	}
	// 更新数据
	updateData := make(map[string]interface{})
	if name != "" {
		updateData["name"] = name
	}
	if sex != "" {
		updateData["sex"] = sex
	}
	if class != "" {
		updateData["class"] = class
	}
	result := DB.Model(&model.Student{}).Where("student_id = ?", studentId).Updates(updateData)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "更新学生信息失败",
		})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "学生不存在",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "学生信息更新成功",
	})

}
func GetStudentList(c *gin.Context) {
	DB := common.GetDB()
	//获取分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	//获取查询参数
	studentId := c.Query("studentId")
	name := c.Query("name")
	sex := c.Query("sex")
	class := c.Query("class")
	//分页限制
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize
	var students []model.Student
	var total int64
	//查询
	query := DB.Model(&model.Student{})
	//模糊匹配
	if studentId != "" {
		query = query.Where("student_id LIKE ?", "%"+studentId+"%")
	}
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}
	if sex != "" {
		query = query.Where("sex LIKE ?", "%"+sex+"%") // 修正：使用 sex 变量
	}
	if class != "" {
		query = query.Where("class LIKE ?", "%"+class+"%") // 修正：使用 class 变量
	}
	query.Count(&total)
	result := query.Offset(offset).Limit(pageSize).Find(&students)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "获取失败",
		})
		return
	}
	var studentList []gin.H
	for _, student := range students {
		studentList = append(studentList, gin.H{
			"studentId": student.StudentID,
			"name":      student.Name,
			"sex":       student.Sex,
			"class":     student.Class,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "success",
		"data": gin.H{
			"studentList": studentList,
			"page_action": gin.H{
				"page":       page,
				"page_size":  pageSize,
				"total":      total,
				"total_page": (int(total) + pageSize - 1) / pageSize,
			},
		},
	})

}
func DeleteStudent(c *gin.Context) {
	DB := common.GetDB()
	var req deleteStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数解析失败",
		})
		return
	}

	// 获取studentId
	studentId := req.StudentId
	//数据验证
	if len(studentId) != 4 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "无效的学生ID",
		})
		return
	}
	var student model.Student
	result := DB.Where("student_id = ?", studentId).First(&student)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"code": 404,
				"msg":  "学生不存在",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "查询学生失败",
			})
		}
		return
	}
	// 删除
	result = DB.Unscoped().Delete(&student)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "删除学生失败",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "学生信息删除成功",
	})
}
func isStudentIDExist(db *gorm.DB, studentId string) bool {
	var student model.Student
	db.Where("student_id = ?", studentId).First(&student)
	if student.StudentID != "" {
		return true
	}
	return false
}

func getStudentByStudentID(db *gorm.DB, studentId string) (*model.Student, error) {
	var student model.Student
	result := db.Where("student_id = ?", studentId).First(&student)
	if result.Error != nil {
		return nil, result.Error
	}
	return &student, nil
}
