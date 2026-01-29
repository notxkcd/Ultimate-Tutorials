package todo

import "testing"

func TestMemoryStore(t *testing.T) {
	s := NewMemoryStore()

	tests := []struct {
		name  string
		title string
	}{
		{"Simple task", "Buy milk"},
		{"Another task", "Wash car"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := s.Create(tt.title)
			if task.Title != tt.title {
				t.Errorf("expected %s, got %s", tt.title, task.Title)
			}
			
			got, err := s.Get(task.ID)
			if err != nil {
				t.Fatalf("failed to get task: %v", err)
			}
			if got.Title != tt.title {
				t.Errorf("expected %s, got %s", tt.title, got.Title)
			}
		})
	}
}
