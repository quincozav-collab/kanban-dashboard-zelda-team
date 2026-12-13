package board

import "testing"

func TestCanAddCard(t *testing.T) {
	cases := []struct {
		name     string
		wipLimit int
		current  int
		want     bool
	}{
		{"sin límite acepta siempre", 0, 100, true},
		{"por debajo del límite acepta", 3, 2, true},
		{"en el límite rechaza", 2, 2, false},
		{"por encima del límite rechaza", 2, 5, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			col := Column{WipLimit: c.wipLimit}
			if got := col.CanAddCard(c.current); got != c.want {
				t.Errorf("CanAddCard(%d) con límite %d = %v; se esperaba %v", c.current, c.wipLimit, got, c.want)
			}
		})
	}
}
