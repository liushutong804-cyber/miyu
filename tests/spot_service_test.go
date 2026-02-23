package tests

import (
	"testing"

	"miyu/internal/models"

	"github.com/stretchr/testify/assert"
)

// TestSpot_TableName 测试表名
func TestSpot_TableName(t *testing.T) {
	spot := models.Spot{}
	assert.Equal(t, "spots", spot.TableName())
}

// TestSpotReview_TableName 测试评价表名
func TestSpotReview_TableName(t *testing.T) {
	review := models.SpotReview{}
	assert.Equal(t, "spot_reviews", review.TableName())
}

// TestSpotType 测试钓点类型常量
func TestSpotType(t *testing.T) {
	assert.Equal(t, models.SpotType("野钓"), models.SpotTypeWild)
	assert.Equal(t, models.SpotType("黑坑"), models.SpotTypeBlackPit)
	assert.Equal(t, models.SpotType("禁钓区"), models.SpotTypeForbidden)
}

// TestIsValidSpotType 测试类型验证
func TestIsValidSpotType(t *testing.T) {
	assert.True(t, models.IsValidSpotType(models.SpotTypeWild))
	assert.True(t, models.IsValidSpotType(models.SpotTypeBlackPit))
	assert.False(t, models.IsValidSpotType(models.SpotType("invalid")))
}
