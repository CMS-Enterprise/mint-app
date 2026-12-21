package resolvers

import (
	"testing"
	"time"

	"github.com/cms-enterprise/mint-app/pkg/helpers"
	"github.com/cms-enterprise/mint-app/pkg/models"
)

func TestCTATDashboardPeriodStart(t *testing.T) {
	eastern := helpers.LoadEastern()
	tests := []struct {
		name   string
		filter models.CTATDashboardRelativeDateFilter
		now    time.Time
		want   time.Time
	}{
		{
			name:   "week begins Sunday across daylight saving change",
			filter: models.CTATDashboardRelativeDateFilterCurrentWeek,
			now:    time.Date(2026, time.March, 8, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.March, 8, 0, 0, 0, 0, eastern),
		},
		{
			name:   "Monday remains in the Sunday week",
			filter: models.CTATDashboardRelativeDateFilterCurrentWeek,
			now:    time.Date(2026, time.March, 9, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.March, 8, 0, 0, 0, 0, eastern),
		},
		{
			name:   "month begins on first day",
			filter: models.CTATDashboardRelativeDateFilterCurrentMonth,
			now:    time.Date(2026, time.December, 21, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.December, 1, 0, 0, 0, 0, eastern),
		},
		{
			name:   "quarter begins in January",
			filter: models.CTATDashboardRelativeDateFilterCurrentQuarter,
			now:    time.Date(2026, time.March, 21, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.January, 1, 0, 0, 0, 0, eastern),
		},
		{
			name:   "calendar year begins in January",
			filter: models.CTATDashboardRelativeDateFilterCurrentCalendarYear,
			now:    time.Date(2026, time.December, 21, 12, 0, 0, 0, eastern),
			want:   time.Date(2026, time.January, 1, 0, 0, 0, 0, eastern),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ctatDashboardPeriodStart(tt.filter, tt.now)
			if got == nil || !got.Equal(tt.want) {
				t.Fatalf("period start = %v, want %v", got, tt.want)
			}
		})
	}
}
