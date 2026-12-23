package board

import "testing"

func TestColumnCanAddCardUsesConfiguredWIPLimit(t *testing.T) {
	tests := []struct {
		name         string
		wipLimit     int
		currentCards int
		want         bool
	}{
		{name: "no limit", wipLimit: 0, currentCards: 20, want: true},
		{name: "below limit", wipLimit: 2, currentCards: 1, want: true},
		{name: "at limit", wipLimit: 2, currentCards: 2, want: false},
		{name: "negative limit is unlimited", wipLimit: -1, currentCards: 20, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			column := Column{WipLimit: test.wipLimit, CurrentCards: test.currentCards}
			if got := column.CanAddCard(); got != test.want {
				t.Fatalf("CanAddCard() = %v; want %v", got, test.want)
			}
		})
	}
}
