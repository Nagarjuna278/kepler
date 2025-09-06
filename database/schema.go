package database

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `json:"username"`
	Email    string `gorm:"primaryKey" json:"email"`
	Password string `json:"password"`
}

type Doc struct {
	gorm.Model
	DocId  int64 `gorm:"primaryKey" json:"docid"`
	Chunks []Chunk
}

type Chunk struct {
	gorm.Model
	ChunkId int64  `gorm:"primaryKey" json:"chunckid"`
	Text    string `json:"text"`
	Order   int64  `json:"order"`
}

type EditChunk struct {
	gorm.Model
	ChunkId int64     `gorm:"foreignKey" json:"chunkid"`
	Offset  int64     `json:"offset"`
	Text    string    `json:"text"`
	Oper    Operation `json:"oper"`
}

type Operation int8

const (
	Add Operation = iota
	Del
	Replace
)

type DocAccess struct {
	gorm.Model
	DocId      int64
	UserId     string
	SharedWith []string
}

type Handler struct {
	DB *gorm.DB
}
