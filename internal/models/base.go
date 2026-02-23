package models

import (
	"database/sql/driver"
	"encoding/binary"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础模型，包含通用字段
type BaseModel struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Point PostGIS 点类型
type Point struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Scan implements the sql.Scanner interface for reading PostGIS geometry
func (p *Point) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		// Could be hex-encoded EWKB from PostGIS
		if len(v) > 0 && (v[0] == 0x00 || v[0] == 0x01) {
			data = v
		} else {
			// Hex-encoded
			data = make([]byte, len(v)/2)
			for i := 0; i < len(data); i++ {
				high := unhex(v[2*i])
				low := unhex(v[2*i+1])
				if high == 0xFF || low == 0xFF {
					return fmt.Errorf("invalid hex byte at position %d", i)
				}
				data[i] = high<<4 | low
			}
		}
	case string:
		data = make([]byte, len(v)/2)
		for i := 0; i < len(data); i++ {
			high := unhex(v[2*i])
			low := unhex(v[2*i+1])
			if high == 0xFF || low == 0xFF {
				return fmt.Errorf("invalid hex byte at position %d", i)
			}
			data[i] = high<<4 | low
		}
	default:
		return fmt.Errorf("cannot scan %T into Point", value)
	}

	// Parse EWKB (Extended Well-Known Binary)
	if len(data) < 21 {
		return fmt.Errorf("EWKB data too short: %d bytes", len(data))
	}

	byteOrder := data[0] // 0=big-endian, 1=little-endian
	var order binary.ByteOrder
	if byteOrder == 1 {
		order = binary.LittleEndian
	} else {
		order = binary.BigEndian
	}

	wkbType := order.Uint32(data[1:5])

	offset := 5
	// Check for SRID flag (0x20000000)
	if wkbType&0x20000000 != 0 {
		offset += 4 // skip SRID
	}

	// Ensure it's a Point type (1)
	geomType := wkbType & 0xFF
	if geomType != 1 {
		return fmt.Errorf("expected Point geometry (type 1), got type %d", geomType)
	}

	if len(data) < offset+16 {
		return fmt.Errorf("EWKB data too short for point coordinates")
	}

	p.Longitude = math.Float64frombits(order.Uint64(data[offset : offset+8]))
	p.Latitude = math.Float64frombits(order.Uint64(data[offset+8 : offset+16]))

	return nil
}

// Value implements the driver.Valuer interface for writing PostGIS geometry
func (p Point) Value() (driver.Value, error) {
	// Return EWKB with SRID 4326, little-endian
	data := make([]byte, 25)
	data[0] = 0x01 // little-endian
	binary.LittleEndian.PutUint32(data[1:5], 0x20000001) // Point with SRID flag
	binary.LittleEndian.PutUint32(data[5:9], 4326)       // SRID
	binary.LittleEndian.PutUint64(data[9:17], math.Float64bits(p.Longitude))
	binary.LittleEndian.PutUint64(data[17:25], math.Float64bits(p.Latitude))
	return data, nil
}

// unhex converts a hex character to its value
func unhex(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	default:
		return 0xFF
	}
}

// SpotType 钓点类型
type SpotType string

const (
	SpotTypeWild      SpotType = "野钓"
	SpotTypeBlackPit  SpotType = "黑坑"
	SpotTypeForbidden SpotType = "禁钓区"
)

// GenerationSource 攻略生成来源
type GenerationSource string

const (
	GenerationSourceAI     GenerationSource = "AI"
	GenerationSourceManual GenerationSource = "MANUAL"
	GenerationSourceCrawl  GenerationSource = "CRAWL"
)

// CrawlStatus 爬虫状态
type CrawlStatus string

const (
	CrawlStatusPending   CrawlStatus = "PENDING"
	CrawlStatusProcessed CrawlStatus = "PROCESSED"
	CrawlStatusFailed    CrawlStatus = "FAILED"
	CrawlStatusIgnored   CrawlStatus = "IGNORED"
)

// FishingLevel 钓鱼水平
type FishingLevel string

const (
	FishingLevelBeginner     FishingLevel = "新手"
	FishingLevelIntermediate FishingLevel = "中级"
	FishingLevelAdvanced     FishingLevel = "高级"
	FishingLevelExpert       FishingLevel = "专家"
)