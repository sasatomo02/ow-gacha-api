package domain

type Hero struct {
	ID       uint   `gorm:"primaryKey;column:id" json:"id"`
	HeroName string `gorm:"column:hero_name"   json:"heroName"`
}
