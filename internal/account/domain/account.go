package domain

type userDb struct {
    Id    int `gorm:"primary_key"`
    Name  string
    Email string
}

func (userDb) TableName() string {
    return "User"
}