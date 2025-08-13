package models

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CustomDate 自定义日期类型，支持多种日期格式
type CustomDate struct {
	time.Time
}

// UnmarshalJSON 自定义JSON解析
func (cd *CustomDate) UnmarshalJSON(data []byte) error {
	str := strings.Trim(string(data), `"`)
	if str == "" || str == "null" {
		cd.Time = time.Time{}
		return nil
	}

	// 尝试解析不同的日期格式
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, str); err == nil {
			cd.Time = t
			return nil
		}
	}

	return fmt.Errorf("无法解析日期格式: %s", str)
}

// MarshalJSON 自定义JSON序列化
func (cd CustomDate) MarshalJSON() ([]byte, error) {
	if cd.Time.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + cd.Time.Format("2006-01-02T15:04:05Z07:00") + `"`), nil
}

// Value 实现driver.Valuer接口，用于数据库存储
func (cd CustomDate) Value() (driver.Value, error) {
	if cd.Time.IsZero() {
		return nil, nil
	}
	return cd.Time, nil
}

// Scan 实现sql.Scanner接口，用于从数据库读取
func (cd *CustomDate) Scan(value interface{}) error {
	if value == nil {
		cd.Time = time.Time{}
		return nil
	}

	switch v := value.(type) {
	case time.Time:
		cd.Time = v
		return nil
	case string:
		t, err := time.Parse("2006-01-02 15:04:05", v)
		if err != nil {
			return err
		}
		cd.Time = t
		return nil
	default:
		return fmt.Errorf("无法扫描 %T 到 CustomDate", value)
	}
}

// ThyroidTest 甲功检查记录 - 针对桥本氏甲状腺炎优化
type ThyroidTest struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 检查日期
	TestDate CustomDate `json:"test_date" gorm:"not null"`

	// 甲功指标 - 针对桥本氏甲状腺炎
	TSH    *float64 `json:"tsh" gorm:"type:decimal(10,3)"`     // 促甲状腺激素 (mIU/L)
	FT3    *float64 `json:"ft3" gorm:"type:decimal(10,3)"`     // 游离三碘甲状腺原氨酸 (pmol/L)
	FT4    *float64 `json:"ft4" gorm:"type:decimal(10,3)"`     // 游离甲状腺素 (pmol/L)
	T3     *float64 `json:"t3" gorm:"type:decimal(10,3)"`      // 三碘甲状腺原氨酸 (nmol/L)
	T4     *float64 `json:"t4" gorm:"type:decimal(10,3)"`      // 甲状腺素 (nmol/L)
	TPOAb  *float64 `json:"tpo_ab" gorm:"type:decimal(10,3)"`  // 抗甲状腺过氧化物酶抗体 (IU/mL)
	AntiTg *float64 `json:"anti_tg" gorm:"type:decimal(10,3)"` // 抗甲状腺球蛋白抗体 (IU/mL) - 桥本氏重要指标

	// 备注信息
	Notes string `json:"notes" gorm:"type:text"`

	// 用药信息（可选）
	Medication string `json:"medication" gorm:"type:text"`
}

// ThyroidReference 甲功指标参考范围
type ThyroidReference struct {
	Indicator string  `json:"indicator"` // 指标名称
	MinValue  float64 `json:"min_value"` // 最小正常值
	MaxValue  float64 `json:"max_value"` // 最大正常值
	Unit      string  `json:"unit"`      // 单位
}

// GetThyroidReferences 获取甲功指标参考范围 - 针对桥本氏甲状腺炎
func GetThyroidReferences() []ThyroidReference {
	return []ThyroidReference{
		{Indicator: "TSH", MinValue: 0.35, MaxValue: 5.1, Unit: "mIU/L"},
		{Indicator: "FT3", MinValue: 2.76, MaxValue: 6.45, Unit: "pmol/L"},
		{Indicator: "FT4", MinValue: 11.20, MaxValue: 23.81, Unit: "pmol/L"},
		{Indicator: "T3", MinValue: 0.89, MaxValue: 2.49, Unit: "nmol/L"},
		{Indicator: "T4", MinValue: 64.35, MaxValue: 186.62, Unit: "nmol/L"},
		{Indicator: "TPO-Ab", MinValue: 0, MaxValue: 9, Unit: "IU/mL"},
		{Indicator: "Anti-Tg", MinValue: 0, MaxValue: 4, Unit: "IU/mL"}, // 桥本氏甲状腺炎重要指标
	}
}

// IsAbnormal 检查指标是否异常
func (t *ThyroidTest) IsAbnormal() map[string]bool {
	references := GetThyroidReferences()
	abnormal := make(map[string]bool)

	values := map[string]*float64{
		"TSH":     t.TSH,
		"FT3":     t.FT3,
		"FT4":     t.FT4,
		"T3":      t.T3,
		"T4":      t.T4,
		"TPO-Ab":  t.TPOAb,
		"Anti-Tg": t.AntiTg,
	}

	for _, ref := range references {
		if value := values[ref.Indicator]; value != nil {
			abnormal[ref.Indicator] = *value < ref.MinValue || *value > ref.MaxValue
		}
	}

	return abnormal
}
