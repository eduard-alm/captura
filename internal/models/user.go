package models

type User struct {
	ID				int64		`json:"id"`
	Email			string		`json:"email" gorm:"not null"`
	PasswordHash	string		`json:"-" gorm:"not null"`
	IsPublic		bool		`json:"is_public" gorm:"not null"`
	Name			string		`json:"name" gorm:"not null"`
	Role			string		`json:"role" gorm:"not null"`  //is admin or member
/* 
	Description		string
	Poza de profil locatie
	si alte chestii de genu, poate de adaugat in viitor
*/
}