package tests

import (
	"testing"

	"miyu/internal/models"

	"github.com/stretchr/testify/assert"
)

// TestCatchLog_GetFishingConditionScore 测试钓鱼条件评分
func TestCatchLog_GetFishingConditionScore(t *testing.T) {
	tests := []struct {
		name     string
		catchLog models.CatchLog
		minScore float64
		maxScore float64
	}{
		{
			name: "最佳条件",
			catchLog: models.CatchLog{
				Temperature: 20,
				Pressure:    1015,
				WindSpeed:   2,
			},
			minScore: 80,
			maxScore: 100,
		},
		{
			name: "高风速",
			catchLog: models.CatchLog{
				Temperature: 20,
				Pressure:    1015,
				WindSpeed:   10,
			},
			minScore: 50,
			maxScore: 80,
		},
		{
			name: "极端温度",
			catchLog: models.CatchLog{
				Temperature: 5,
				Pressure:    1000,
				WindSpeed:   0,
			},
			minScore: 40,
			maxScore: 70,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := tt.catchLog.GetFishingConditionScore()
			assert.GreaterOrEqual(t, score, tt.minScore)
			assert.LessOrEqual(t, score, tt.maxScore)
		})
	}
}

// TestCatchLog_IsGoodFishingWeather 测试好天气判断
func TestCatchLog_IsGoodFishingWeather(t *testing.T) {
	good := models.CatchLog{
		Temperature: 20,
		Pressure:    1015,
		WindSpeed:   2,
	}
	assert.True(t, good.IsGoodFishingWeather())

	bad := models.CatchLog{
		Temperature: 5,
		Pressure:    990,
		WindSpeed:   15,
	}
	assert.False(t, bad.IsGoodFishingWeather())
}

// TestCatchLog_BeforeCreate 测试创建前钩子
func TestCatchLog_BeforeCreate(t *testing.T) {
	cl := &models.CatchLog{}
	err := cl.BeforeCreate()
	assert.NoError(t, err)
	assert.NotNil(t, cl.PhotoURLs)
	assert.Len(t, cl.PhotoURLs, 0)
}

// TestCatchLog_ScoreBounds 测试评分边界
func TestCatchLog_ScoreBounds(t *testing.T) {
	// 极端条件下评分不应超出 0-100
	extreme := models.CatchLog{
		Temperature: -20,
		Pressure:    900,
		WindSpeed:   30,
	}
	score := extreme.GetFishingConditionScore()
	assert.GreaterOrEqual(t, score, 0.0)
	assert.LessOrEqual(t, score, 100.0)
}
