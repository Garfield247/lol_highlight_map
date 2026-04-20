package model

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// BaseModel 定义通用字段
type BaseModel struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	CreatedBy string    `gorm:"size:64;not null;default:''"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedBy string    `gorm:"size:64;not null;default:''"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
	Visible   int8      `gorm:"not null;default:1"` // 0 隐藏 / 1 可见
	IsDeleted int8      `gorm:"not null;default:0"` // 逻辑删除
}

// User 用户表
type User struct {
	BaseModel
	Username   string `gorm:"size:64;uniqueIndex;not null"`
	UserID     string `gorm:"size:64;uniqueIndex;not null"` // 可选的业务 ID
	Avatar     string `gorm:"size:255"`
	Phone      string `gorm:"size:32"`
	Email      string `gorm:"size:128"`
	Password   string `gorm:"size:255;not null"`  // 存储哈希后的密码
	Identity   int8   `gorm:"not null;default:0"` // 0 普通 / 1 管理员 / 2 超管
	Disabled   int8   `gorm:"not null;default:0"`
	Registered time.Time
}

// Region 赛区表
type Region struct {
	BaseModel
	Abbr      string `gorm:"size:16;uniqueIndex;not null"` // 赛区缩写
	Name      string `gorm:"size:64;not null"`             // 全称
	Logo      string `gorm:"size:255"`
	FoundedAt time.Time
	Intro     string `gorm:"type:text"`
}

// Team 战队表
type Team struct {
	BaseModel
	Abbr        string `gorm:"size:32;not null"`
	Name        string `gorm:"size:64;not null"`
	Logo        string `gorm:"size:255"`
	Intro       string `gorm:"type:text"`
	RegionID    int64  `gorm:"index;not null"`
	FoundedAt   time.Time
	DisbandedAt *time.Time
	PrevTeamID  *int64
}

// Player 选手表
type Player struct {
	BaseModel
	GameName    string `gorm:"size:64;not null"` // 选手简称
	RealName    string `gorm:"size:64"`
	Avatar      string `gorm:"size:255"`
	FunnyAvatar string `gorm:"size:255"`
	Number      string `gorm:"size:32"`
	DebutAt     *time.Time
	RetireAt    *time.Time
}

// Event 赛事表
type Event struct {
	BaseModel
	Year      int64  `gorm:"index;not null"`
	Name      string `gorm:"size:128;not null"`
	EventType string `gorm:"size:32"`
	Stage     string `gorm:"size:64"`
	Intro     string `gorm:"type:text"`
	StartAt   time.Time
	EndAt     time.Time
}

// Match 对局表
type Match struct {
	BaseModel
	EventID    int64  `gorm:"index;not null"`
	Stage      string `gorm:"size:64"`
	Bo         int64
	GameIndex  int64 `gorm:"not null"` // 第几局
	RedTeamID  int64 `gorm:"not null"`
	BlueTeamID int64 `gorm:"not null"`
	RedScore   int64 `gorm:"not null"`
	BlueScore  int64 `gorm:"not null"`
	StartAt    time.Time
}

// Highlight 名(冥)场面表
type Highlight struct {
	BaseModel
	Name          string  `gorm:"size:255;not null"`
	MapX          float64 `gorm:"not null"`           // 归一化坐标 X
	MapY          float64 `gorm:"not null"`           // 归一化坐标 Y
	StartSecond   int64   `gorm:"not null;default:0"` // 视频起始秒数，用于 B 站精准空降
	EventID       int64   `gorm:"index;not null"`
	MatchID       int64   `gorm:"index;not null"`
	PlayerID      int64   `gorm:"index;not null"`
	SceneType     int8    `gorm:"not null;default:0"` // 0 名 / 1 冥
	Description   string  `gorm:"type:text"`
	VideoPlatform string  `gorm:"size:32"`
	VideoEmbed    string  `gorm:"type:text"`
}

// NewDB 初始化 Gorm DB，并自动迁移表结构
func NewDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&User{},
		&Region{},
		&Team{},
		&Player{},
		&Event{},
		&Match{},
		&Highlight{},
	); err != nil {
		return nil, err
	}

	// 确保默认管理员存在
	if err := ensureDefaultAdmin(db); err != nil {
		return nil, err
	}

	return db, nil
}

// ensureDefaultAdmin 创建默认管理员账号 admin/admin（如果不存在）
func ensureDefaultAdmin(db *gorm.DB) error {
	var count int64
	if err := db.Model(&User{}).Where("username = ?", "admin").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := &User{
		Username:   "admin",
		UserID:     "admin",
		Password:   string(hashed),
		Identity:   2, // 超管
		Registered: time.Now(),
	}
	return db.Create(admin).Error
}
