package domains

import "testing"

func TestArticlePage(t *testing.T) {
	tests := []struct {
		page, size, count             int64
		wantPage, wantSize, wantPages int64
	}{
		{0, 0, 0, 1, 10, 0},
		{9, 10, 21, 3, 10, 3},
		{1, 101, 201, 1, 100, 3},
		{2, 10, 20, 2, 10, 2},
	}
	for _, tt := range tests {
		page, size, pages := articlePage(tt.page, tt.size, tt.count)
		if page != tt.wantPage || size != tt.wantSize || pages != tt.wantPages {
			t.Errorf("articlePage(%d, %d, %d) = %d, %d, %d", tt.page, tt.size, tt.count, page, size, pages)
		}
	}
}
