package discord

import "testing"

func TestRoleDestinationIndexFromPosition(t *testing.T) {
	tests := []struct {
		name      string
		roleCount int
		position  int
		wantIndex int
	}{
		{name: "lowest custom role", roleCount: 4, position: 1, wantIndex: 3},
		{name: "middle custom role", roleCount: 4, position: 2, wantIndex: 2},
		{name: "highest custom role", roleCount: 4, position: 3, wantIndex: 1},
		{name: "clamped below everyone", roleCount: 4, position: 99, wantIndex: 1},
		{name: "clamped above lowest", roleCount: 4, position: 0, wantIndex: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIndex := roleIndexFromPosition(tt.roleCount, tt.position)
			if gotIndex != tt.wantIndex {
				t.Fatalf("got index %d, want %d", gotIndex, tt.wantIndex)
			}
		})
	}
}
