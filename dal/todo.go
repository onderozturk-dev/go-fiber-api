package dal

type Todo struct {
	ID       int
	Title    string
	Complete bool `gorm:"default:false"`
}