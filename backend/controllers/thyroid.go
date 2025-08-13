package controllers

import (
	"net/http"
	"strconv"
	"time"

	"healthy-backend/database"
	"healthy-backend/models"

	"github.com/gin-gonic/gin"
)

// ThyroidTestRequest 请求数据结构 - 针对桥本氏甲状腺炎
type ThyroidTestRequest struct {
	TestDate   string   `json:"test_date"`
	TSH        *float64 `json:"tsh"`
	FT3        *float64 `json:"ft3"`
	FT4        *float64 `json:"ft4"`
	T3         *float64 `json:"t3"`
	T4         *float64 `json:"t4"`
	TPOAb      *float64 `json:"tpo_ab"`
	AntiTg     *float64 `json:"anti_tg"` // 桥本氏甲状腺炎重要指标
	Notes      string   `json:"notes"`
	Medication string   `json:"medication"`
}

// CreateThyroidTest 创建甲功检查记录
func CreateThyroidTest(c *gin.Context) {
	var req ThyroidTestRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求数据格式错误",
			"details": err.Error(),
		})
		return
	}

	// 解析日期
	var testDate time.Time
	if req.TestDate != "" {
		var err error
		// 尝试解析不同的日期格式
		formats := []string{
			"2006-01-02",
			"2006-01-02T15:04:05Z07:00",
			"2006-01-02T15:04:05Z",
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05",
		}

		for _, format := range formats {
			if testDate, err = time.Parse(format, req.TestDate); err == nil {
				break
			}
		}

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "日期格式错误",
				"details": "请使用 YYYY-MM-DD 格式",
			})
			return
		}
	} else {
		testDate = time.Now()
	}

	// 创建测试记录
	test := models.ThyroidTest{
		TestDate:   models.CustomDate{Time: testDate},
		TSH:        req.TSH,
		FT3:        req.FT3,
		FT4:        req.FT4,
		T3:         req.T3,
		T4:         req.T4,
		TPOAb:      req.TPOAb,
		AntiTg:     req.AntiTg,
		Notes:      req.Notes,
		Medication: req.Medication,
	}

	db := database.GetDB()
	if err := db.Create(&test).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "创建记录失败",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "记录创建成功",
		"data":     test,
		"abnormal": test.IsAbnormal(),
	})
}

// GetThyroidTests 获取甲功检查记录列表
func GetThyroidTests(c *gin.Context) {
	var tests []models.ThyroidTest

	db := database.GetDB()

	// 支持分页
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	offset := (page - 1) * pageSize

	// 按检查日期倒序排列
	if err := db.Order("test_date DESC").Offset(offset).Limit(pageSize).Find(&tests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "查询记录失败",
			"details": err.Error(),
		})
		return
	}

	// 获取总记录数
	var total int64
	db.Model(&models.ThyroidTest{}).Count(&total)

	c.JSON(http.StatusOK, gin.H{
		"data": tests,
		"pagination": gin.H{
			"page":      page,
			"page_size": pageSize,
			"total":     total,
		},
	})
}

// GetThyroidTest 获取单个甲功检查记录
func GetThyroidTest(c *gin.Context) {
	id := c.Param("id")
	var test models.ThyroidTest

	db := database.GetDB()
	if err := db.First(&test, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "记录不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     test,
		"abnormal": test.IsAbnormal(),
	})
}

// UpdateThyroidTest 更新甲功检查记录
func UpdateThyroidTest(c *gin.Context) {
	id := c.Param("id")
	var test models.ThyroidTest

	db := database.GetDB()
	if err := db.First(&test, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "记录不存在",
		})
		return
	}

	var req ThyroidTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求数据格式错误",
			"details": err.Error(),
		})
		return
	}

	// 解析日期
	if req.TestDate != "" {
		var err error
		var testDate time.Time
		// 尝试解析不同的日期格式
		formats := []string{
			"2006-01-02",
			"2006-01-02T15:04:05Z07:00",
			"2006-01-02T15:04:05Z",
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05",
		}

		for _, format := range formats {
			if testDate, err = time.Parse(format, req.TestDate); err == nil {
				break
			}
		}

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "日期格式错误",
				"details": "请使用 YYYY-MM-DD 格式",
			})
			return
		}
		test.TestDate = models.CustomDate{Time: testDate}
	}

	// 更新其他字段
	test.TSH = req.TSH
	test.FT3 = req.FT3
	test.FT4 = req.FT4
	test.T3 = req.T3
	test.T4 = req.T4
	test.TPOAb = req.TPOAb
	test.AntiTg = req.AntiTg
	test.Notes = req.Notes
	test.Medication = req.Medication

	if err := db.Save(&test).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "更新记录失败",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "记录更新成功",
		"data":     test,
		"abnormal": test.IsAbnormal(),
	})
}

// DeleteThyroidTest 删除甲功检查记录
func DeleteThyroidTest(c *gin.Context) {
	id := c.Param("id")

	db := database.GetDB()
	if err := db.Delete(&models.ThyroidTest{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "删除记录失败",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "记录删除成功",
	})
}

// GetThyroidReferences 获取甲功指标参考范围
func GetThyroidReferences(c *gin.Context) {
	references := models.GetThyroidReferences()
	c.JSON(http.StatusOK, gin.H{
		"data": references,
	})
}

// GetThyroidTrends 获取甲功指标趋势数据
func GetThyroidTrends(c *gin.Context) {
	var tests []models.ThyroidTest

	db := database.GetDB()

	// 获取最近的检查记录，按日期升序排列
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err := db.Order("test_date ASC").Limit(limit).Find(&tests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "查询趋势数据失败",
			"details": err.Error(),
		})
		return
	}

	// 构造趋势数据
	trends := make(map[string][]interface{})
	dates := make([]string, 0)

	for _, test := range tests {
		dateStr := test.TestDate.Time.Format("2006-01-02")
		dates = append(dates, dateStr)

		// 为每个指标构造数据点
		indicators := map[string]*float64{
			"TSH":     test.TSH,
			"FT3":     test.FT3,
			"FT4":     test.FT4,
			"T3":      test.T3,
			"T4":      test.T4,
			"TPO-Ab":  test.TPOAb,
			"Anti-Tg": test.AntiTg,
		}

		for indicator, value := range indicators {
			if trends[indicator] == nil {
				trends[indicator] = make([]interface{}, 0)
			}
			if value != nil {
				trends[indicator] = append(trends[indicator], *value)
			} else {
				trends[indicator] = append(trends[indicator], nil)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"dates":      dates,
		"trends":     trends,
		"references": models.GetThyroidReferences(),
	})
}
