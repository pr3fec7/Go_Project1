package models

// CategoryStat — сумма трат по одной категории.
type CategoryStat struct {
	CategoryName string  `json:"category_name"`
	Total        float64 `json:"total"`
}

// MonthStat — сумма трат за один месяц.
type MonthStat struct {
	Month  int     `json:"month"`
	Total  float64 `json:"total"`
}